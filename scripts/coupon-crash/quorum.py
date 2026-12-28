"""Disposable MySQL Group Replication and application partition tests."""
import os
import subprocess as sp
import time

import durable
from run import base, dc, here, check, fixture, ready, sql, project, kill
from durable import wait_for, quantities, mongo, paid

base.extend(["-f", str(here / "quorum.yml")])
nodes = ("cms", "east", "west")
os.environ["QA_WRITER"] = "cmsdb"
os.environ.pop("QA_CMS_DB", None)


def launch():
    print(project)
    dc("up", "-d", "--wait", "cmsdb", "eastdb", "westdb")


def bootstrap():
    for node in nodes:
        print(node, sql(node, "SELECT @@server_id,@@group_replication_local_address,@@gtid_mode,@@group_replication_start_on_boot"))
        if sql(node, "SELECT @@gtid_mode") == "ON": continue
        sql(node, """SET PERSIST enforce_gtid_consistency=ON;
            SET GLOBAL gtid_mode=OFF_PERMISSIVE;
            SET GLOBAL gtid_mode=ON_PERMISSIVE;
            SET PERSIST gtid_mode=ON;""")
    account = os.urandom(16).hex()
    for node in nodes:
        sql(node, f"""SET SESSION sql_log_bin=0;
            CREATE USER IF NOT EXISTS 'qa_sync'@'%' IDENTIFIED BY '{account}';
            ALTER USER 'qa_sync'@'%' IDENTIFIED BY '{account}';
            SET PERSIST group_replication_recovery_get_public_key=ON;
            GRANT REPLICATION SLAVE ON *.* TO 'qa_sync'@'%';
            CHANGE REPLICATION SOURCE TO SOURCE_USER='qa_sync',SOURCE_PASSWORD='{account}'
            FOR CHANNEL 'group_replication_recovery';""")
    try:
        sql("cms", "SET GLOBAL group_replication_bootstrap_group=ON; START GROUP_REPLICATION;")
    finally:
        sql("cms", "SET GLOBAL group_replication_bootstrap_group=OFF")
    for node in nodes[1:]:
        sql(node, "START GROUP_REPLICATION")
    wait_for(lambda: len(online("cms")) == 3)
    for node in nodes:
        sql(node, "SET PERSIST group_replication_start_on_boot=ON")
    print("Three members online", online("cms"))


def online(node):
    return sql(node, "SELECT MEMBER_HOST,MEMBER_ROLE FROM performance_schema.replication_group_members WHERE MEMBER_STATE='ONLINE'").splitlines()


def lag_test():
    # Hold a global read lock on only one replica while its peers commit.
    holder = sp.Popen([*base, "exec", "-T", "westdb", "sh", "-c",
        'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB cms_db'],
        stdin=sp.PIPE, stdout=sp.DEVNULL, stderr=sp.DEVNULL, text=True)
    holder.stdin.write("FLUSH TABLES WITH READ LOCK; SELECT GET_LOCK('qa_hold',0); SELECT SLEEP(240);\n")
    holder.stdin.close()
    lock = "SELECT IFNULL(IS_USED_LOCK('qa_hold'),0)"
    wait_for(lambda:sql("west", lock) != "0", 30)
    session = int(sql("west", lock))
    try:
        oid = paid("lag_checkout")
        quantities("9:0")
        check("east", "SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL", oid)
        check("west", "SELECT COUNT(*) FROM coupon_redemptions", "0")
        check("west", "SELECT @@super_read_only", "1")
        # Confirm that a second checkout cannot take the already used coupon.
        reply = dc("exec", "-T", "fixture", "/tmp/client", "lag_competitor", check=False)
        print("Competing checkout", reply[:120])
        assert "FailedPrecondition" in reply and "coupon" in reply
        check("order", "SELECT COUNT(*) FROM payment_db.payments", "1")
    finally:
        started = time.monotonic()
        if session:
            sql("west", f"KILL CONNECTION {session}")
        holder.wait(timeout=15)
    wait_for(lambda:sql("west", "SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL") == oid)
    print("Replica caught up after lock release in %.1fs"%(time.monotonic() - started))
    return oid


def container(node):
    # Only names in this run's randomly named Compose project are addressable.
    return project + "-" + node + "-1"


def network(service, connect):
    cmd = ["docker", "network", "connect" if connect else "disconnect"]
    if connect:
        cmd+=["--alias", service]
    sp.run([*cmd, project + "_default", container(service)], check=True, timeout=25)


def read_node(node, query):
    result = sp.run(["docker", "exec", "-i", container(node + "db"), "sh", "-c",
                   'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB cms_db'],
                  input=query, text=True, capture_output=True, timeout=12)
    return result.stdout.strip() if result.returncode == 0 else ""


def elected():
    # Consult all members independently via the local Docker control plane.
    # An isolated node cannot make routing decisions on its own.
    votes = {}
    writable = set()
    for node in nodes:
        output = read_node(node, """SELECT MEMBER_HOST,@@global.super_read_only
            FROM performance_schema.replication_group_members
            WHERE MEMBER_ROLE='PRIMARY' AND MEMBER_STATE='ONLINE' AND
              (SELECT COUNT(*) FROM performance_schema.replication_group_members WHERE MEMBER_STATE='ONLINE')>=2""")
        if not output:
            continue
        leader, readonly = output.split()
        if leader not in {n + "db" for n in nodes}:
            continue
        votes.setdefault(leader, set()).add(node)
        if leader == node + "db" and readonly == "0":
            writable.add(leader)
    return next((name for name in writable if len(votes[name]) >= 2), None)


def watch_writer(stop):
    # MySQL owns election and fencing. This QA-only monitor follows its result.
    while not stop.wait(2):
        try:
            target = elected()
        except sp.TimeoutExpired:
            continue
        if not target or target == os.environ["QA_WRITER"]:
            continue
        print("Detected elected writer", target, flush=True)
        os.environ["QA_WRITER"] = target
        dc("up", "-d", "--no-deps", "--force-recreate", "cms")
        ready()
        print("CMS ready on", target, flush=True)


def converged(active, restored):
    expected = f"{active}\t{restored}"
    query = "SELECT COALESCE(SUM(restored_at IS NULL),0),COUNT(restored_at) FROM coupon_redemptions"
    return all(read_node(node, query) == expected for node in nodes)


def verify_orders(total, cancelled):
    check("order", "SELECT COUNT(*),SUM(status='cancelled'),SUM(status='paid') FROM orders",
          f"{total}\t{cancelled}\t{total - cancelled}")
    check("order", """SELECT COUNT(*),COUNT(DISTINCT p.order_id),SUM(p.captured_amount)
        FROM payment_db.payments p JOIN orders o ON BINARY p.order_id=BINARY o.order_id
        AND BINARY p.payment_id=BINARY o.payment_id
        WHERE p.status='captured' AND p.captured_amount=o.total_amount AND o.discount_amount=30""",
          f"{total}\t{total}\t{total*269}")
    check("order", "SELECT COUNT(*) FROM payment_db.payments", str(total))
    check("order", "SELECT COUNT(*) FROM order_outbox_events WHERE event_type='OrderPaid'", str(total))
    wait_for(lambda: sql("order", "SELECT COUNT(*) FROM order_inventory_actions") == "0")
    quantities(f"{10 - total + cancelled}:0")
    assert mongo("print(db.inventory_reservations.countDocuments({status:'released'}))") == str(cancelled)
    assert mongo("print(db.inventory_reservations.countDocuments({status:'committed'}))") == str(total - cancelled)


def new_order(key, total):
    oid = fixture("/tmp/client", key)
    print("Checkout", oid)
    wait_for(lambda:sql("order", f"SELECT status FROM orders WHERE order_id='{oid}'") == "paid")
    assert fixture("/tmp/client", key) == oid
    wait_for(lambda:converged(1, total - 1))
    for n in nodes:
        check(n, "SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL", oid)
    verify_orders(total, total - 1)
    return oid


def fail(oid, total, partition):
    from concurrent.futures import ThreadPoolExecutor
    from threading import Event
    old = elected()
    assert old and old == os.environ["QA_WRITER"]
    stop = Event()
    with ThreadPoolExecutor(max_workers=1) as pool:
        monitor = pool.submit(watch_writer, stop)
        try:
            start = time.monotonic()
            if partition:
                network(old, False)
            else:
                kill(old)
            fixture("/tmp/client", "cancel", oid)
            print("Cancellation pending rows", sql("order", "SELECT COUNT(*) FROM order_coupon_releases"))
            wait_for(lambda:monitor.done() or os.environ["QA_WRITER"] != old, 100)
        finally:
            stop.set()
        monitor.result()
    print("Election and CMS rerouting in %.1fs"%(time.monotonic() - start))
    current = elected()
    assert current and current != old and current == os.environ["QA_WRITER"]
    wait_for(lambda:sql("order", "SELECT COUNT(*) FROM order_coupon_releases") == "0", 90)
    check(current[: - 2], "SELECT COUNT(*) FROM coupon_redemptions WHERE restored_at IS NOT NULL", str(total))
    verify_orders(total, total)
    if partition:
        wait_for(lambda:read_node(old[: - 2], "SELECT @@global.super_read_only") == "1", 60)
        attempt = sp.run(["docker", "exec", "-i", container(old), "sh", "-c",
            'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB cms_db'],
            input="UPDATE coupons SET discount_value=31 WHERE code='CRASHQA'",
            text=True, capture_output=True, timeout=10)
        assert attempt.returncode and "1290" in attempt.stderr, "minority was not read-only"
        print("Isolated primary refused write")
        network(old, True)
        dc("restart", old)
    else:
        dc("start", old)
    wait_for(lambda: all(len(read_node(n, "SELECT MEMBER_HOST FROM performance_schema.replication_group_members WHERE MEMBER_STATE='ONLINE'").splitlines()) == 3 for n in nodes), 120)
    wait_for(lambda:converged(0, total))
    assert elected() == current
    check(old[: - 2], "SELECT @@global.super_read_only,discount_value FROM coupons WHERE code='CRASHQA'", "1\t30")
    print(old, "rejoined read-only, all redemptions restored")


def isolate_order(key):
    # Leave provider callbacks and Payment MySQL online, but cut the route
    # to Order Service before the local mock sends its delayed webhook.
    oid = fixture("/tmp/client", key)
    network("orders", False)
    print("Order network isolated", oid)
    try:
        wait_for(lambda:sql("order", f"SELECT status FROM payment_db.payments WHERE order_id='{oid}'") == "captured")
        check("order", f"SELECT status FROM orders WHERE order_id='{oid}'", "pending_payment")
        check("order", "SELECT COUNT(*) FROM payment_db.payment_order_outbox", "1")
        wait_for(lambda:sql("order", "SELECT COUNT(*) FROM payment_db.payment_order_outbox WHERE attempts>0") == "1")
        kill("mock")
        kill("payments")
        check("order", "SELECT COUNT(*) FROM payment_db.payment_order_outbox", "1")
    finally:
        sp.run(["docker", "network", "connect", "--alias", "orders", "--alias", "order-service",
                project + "_default", container("orders")], check=True, timeout=30)
    dc("start", "payments")
    dc("start", "mock")
    ready()
    wait_for(lambda:sql("order", f"SELECT status FROM orders WHERE order_id='{oid}'") == "paid", 90)
    wait_for(lambda:sql("order", "SELECT COUNT(*) FROM payment_db.payment_order_outbox") == "0")
    assert fixture("/tmp/client", key) == oid
    return oid


def verify_final(oid, total):
    verify_orders(total, total - 1)
    wait_for(lambda:converged(1, total - 1))
    for node in nodes:
        check(node, "SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL", oid)
    check("order", "SELECT COUNT(*) FROM payment_db.payment_webhook_events WHERE processed=1", str(total))
    for table in ("order_coupon_releases", "order_inventory_actions", "payment_db.payment_order_outbox"):
        check("order", f"SELECT COUNT(*) FROM {table}", "0")
    ledger = dc("exec", "-T", "mock", "node", "-e", """
        const db=new(require('node:sqlite').DatabaseSync)(process.env.QA_MOCK_DB,{readOnly:true})
        const rows=db.prepare("SELECT payload FROM ledger WHERE kind='intent'").all()
        console.log(rows.map(r=>JSON.parse(r.payload)).filter(p=>p.status==='succeeded')
          .map(p=>[p.metadata.payment_id,p.metadata.order_id,p.amount].join('\\t')).sort().join('\\n'))
    """)
    assert ledger == sql("order", "SELECT payment_id,order_id,captured_amount FROM payment_db.payments ORDER BY payment_id")
    print("All three members, stock and payment ledgers agree")


if __name__ == "__main__":
    try:
        launch()
        bootstrap()
        durable.init()
        first = lag_test()
        verify_orders(1, 0)
        fail(first, 1, False)
        second = new_order("split_checkout", 2)
        fail(second, 2, True)
        third = isolate_order("webhook_split")
        verify_final(third, 3)
    finally:
        dc("down", "--timeout", "8")
