"""Local persistent storage and replication tests in a fresh private Compose project."""
import os
import re
import subprocess as sp
import time

import durable
from run import base, check, dc, fixture, here, kill, ready, sql
from durable import init, mongo, paid, quantities, wait_for

base.extend(["-f", str(here / "resilience.yml")])
os.environ["QA_CMS_DB"] = "cmsdb"
os.environ["QA_ORDER_VOLUME"] = "orders-data"


def position():
    values = sql("cms", "SHOW BINARY LOG STATUS").split()
    assert re.fullmatch(r"[a-zA-Z0-9_.-]+", values[0])
    return values[0], int(values[1])


def synced():
    logfile, offset = position()
    result = sql("standby", f"SELECT SOURCE_POS_WAIT('{logfile}',{offset},45)")
    assert result.isdigit(), "Replica did not reach source position"
    print("Standby applied", logfile, offset)


def replicate():
    dc("up", "-d", "--wait", "--no-deps", "standbydb")
    assert sql("standby","SELECT @@server_uuid") != sql("cms","SELECT @@server_uuid")
    account = os.urandom(16).hex()
    # The source is quiescent until the first checkout. All data is synthetic.
    sql("cms", f"CREATE USER 'qa_replica'@'%' IDENTIFIED BY '{account}'; GRANT REPLICATION SLAVE ON *.* TO 'qa_replica'@'%';")
    snapshot = dc("exec", "-T", "cmsdb", "sh","-c",
                  'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqldump --single-transaction --source-data=2 --no-tablespaces --set-gtid-purged=OFF cms_db')
    match = re.search(r"SOURCE_LOG_FILE='([a-zA-Z0-9_.-]+)', SOURCE_LOG_POS=(\d+)", snapshot)
    assert match, "Missing source snapshot coordinates"
    sql("standby", snapshot)
    logfile, offset = match.groups()
    sql("standby", f"""CHANGE REPLICATION SOURCE TO SOURCE_HOST='cmsdb',
        SOURCE_USER='qa_replica', SOURCE_PASSWORD='{account}', GET_SOURCE_PUBLIC_KEY=1,
        SOURCE_LOG_FILE='{logfile}', SOURCE_LOG_POS={int(offset)};
        SET GLOBAL super_read_only=ON; START REPLICA;""")
    wait_for(lambda: sql("standby","SHOW REPLICA STATUS").split("\t")[10:12] == ["Yes","Yes"])
    synced()
    print("Replication running")


def assert_paid(oid, key):
    assert fixture("/tmp/client", key) == oid
    check("order", f"SELECT COUNT(*) FROM orders WHERE order_id='{oid}' AND status='paid' AND total_amount=269", "1")
    check("order", f"SELECT COUNT(*) FROM payment_db.payments WHERE order_id='{oid}' AND captured_amount=269 AND status='captured'", "1")
    check("order", f"SELECT COUNT(*) FROM order_outbox_events WHERE aggregate_id='{oid}' AND event_type='OrderPaid'", "1")
    check("cms","SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL",oid)
    quantities("9:0")
    assert mongo(f"print(db.inventory_reservations.countDocuments({{order_id:'{oid}',status:'committed'}}))")=="1"


def failover(oid):
    synced()
    check("standby","SELECT @@global.super_read_only","1")
    check("standby","SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL",oid)
    kill("cmsdb")
    fixture("/tmp/client","cancel",oid)
    check("order","SELECT COUNT(*) FROM order_coupon_releases WHERE ready=1","1")
    # Fence the former primary before permitting writes to the standby.
    assert not dc("ps","--status","running","-q","cmsdb")
    sql("standby","STOP REPLICA; SET GLOBAL super_read_only=OFF; SET GLOBAL read_only=OFF;")
    os.environ["QA_CMS_DB"]="standbydb"
    dc("up","-d","--no-deps","--force-recreate","cms")
    ready()
    durable.drained(80)
    check("standby", f"SELECT COUNT(*) FROM coupon_redemptions WHERE order_id='{oid}' AND restored_at IS NOT NULL","1")
    quantities("10:0")
    print("Promoted synchronized standby and replayed cancellation")


def power_loss(oid):
    # Simulate loss of volatile state, including an in-flight SQL transaction.
    check("order","SELECT @@innodb_flush_log_at_trx_commit,@@sync_binlog","1\t1")
    sql("order","CREATE TABLE volatile_probe (id INT PRIMARY KEY) ENGINE=MEMORY; INSERT INTO volatile_probe VALUES(1)")
    check("order","SELECT COUNT(*) FROM volatile_probe","1")
    tx = sp.Popen([*base, "exec","-T","orderdb","sh","-c",
                   'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB order_db'],
                  stdin=sp.PIPE,stdout=sp.DEVNULL,stderr=sp.DEVNULL,text=True)
    tx.stdin.write(f"""START TRANSACTION;
        UPDATE orders SET status='cancelled' WHERE order_id='{oid}';
        UPDATE payment_db.payments SET refunded_amount=100 WHERE order_id='{oid}';
        SELECT GET_LOCK('qa_power_ready', 0); SELECT SLEEP(300);
        """)
    tx.stdin.close()
    wait_for(lambda: sql("order","SELECT IS_USED_LOCK('qa_power_ready') IS NOT NULL")=="1")
    names = dc("ps","--services","--status","running").splitlines()
    assert set(names)=={"orders","orderdb","cms","standbydb","mongo","products","payments","mock","fixture"}
    dc("kill","-s","SIGKILL",*names)
    tx.wait(timeout=20)
    assert tx.returncode != 0
    states=dc("ps","-a","--format","{{.Service}} {{.ExitCode}}")
    print(states)
    assert all(f"{name} 137" in states.splitlines() for name in names)
    dc("up","-d","--wait","--no-deps","orderdb","standbydb")
    check("order","SELECT COUNT(*) FROM volatile_probe","0")
    check("order",f"SELECT refunded_amount FROM payment_db.payments WHERE order_id='{oid}'","0")
    dc("start","mongo","fixture")
    wait_for(lambda: dc("exec","-T","mongo","mongosh","--quiet","--eval","print(db.hello().isWritablePrimary)",check=False)=="true")
    dc("exec","-d","fixture","node","/tmp/fixture.cjs")
    dc("start","products","payments","cms","orders")
    dc("start","mock")
    ready()
    assert_paid(oid,"after_promotion")
    check("order","SELECT COUNT(*) FROM order_inventory_actions","0")
    print("Volatile data lost, open transaction rolled back, committed capture intact")


def offline_storage():
    # The original volume is read-only in this container. No host device
    # or pre-existing application volume is available to the injector.
    dc("stop","-t","45","orderdb")
    assert not dc("ps","--status","running","-q","orderdb")
    print(dc("run","--rm","--no-deps","copy", """
        test ! -e /clone/mysql && test ! -e /restored/mysql || exit 1
        cp -a /source/. /clone/
        cp -a /source/. /restored/
        table=payment_db/payments.ibd
        test -f /clone/$table
        test $(stat -c%s /clone/$table) -gt 81920
        (cd /source && sha256sum "$table" order_db/orders.ibd) > /tmp/check
        (cd /restored && sha256sum -c /tmp/check)
        (cd /clone && sha256sum -c /tmp/check)
        # Overwrite part of the clustered index page in the disposable copy.
        printf 'QA-DAMAGED-PAGE' | dd of=/clone/$table bs=1 seek=65736 conv=notrunc,fsync
        (cd /clone && ! sha256sum -c /tmp/check)
        (cd /source && sha256sum -c /tmp/check)
    """))


def local_ready(name):
    return dc("exec","-T",name,"sh","-c",
              'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB -e "SELECT 1"',check=False)=="1"


def corruption():
    dc("up","-d","--no-deps","damageddb")
    wait_for(lambda: local_ready("damageddb") or not dc("ps","--status","running","-q","damageddb"))
    result=dc("exec","-T","damageddb","sh","-c",
              'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB -e "CHECK TABLE payment_db.payments EXTENDED"',check=False)
    logs=dc("logs","--no-color","damageddb")
    assert re.search(r"corrupt|checksum mismatch|page may be",logs+result,re.I), "No corruption diagnosis from MySQL"
    print("MySQL detected corrupt payment data")
    dc("stop","damageddb")
    dc("up","-d","--no-deps","restoredb")
    wait_for(lambda:local_ready("restoredb"))
    check("restore","CHECK TABLE payment_db.payments EXTENDED","payment_db.payments\tcheck\tstatus\tOK")
    check("restore","SELECT COUNT(*),SUM(captured_amount),SUM(refunded_amount) FROM payment_db.payments WHERE status='captured'","2\t538\t0")
    check("restore","SELECT COUNT(*) FROM orders WHERE status='cancelled'","1")
    check("restore","SELECT COUNT(*) FROM orders WHERE status='paid'","1")
    check("restore","SELECT COUNT(*) FROM order_coupon_releases","0")
    check("restore","SELECT COUNT(*) FROM order_inventory_actions","0")
    dc("stop","restoredb")
    dc("up","-d","--wait","--no-deps","orderdb")
    ready()


def switch_to_restore(oid):
    assert not dc("ps","--status","running","-q","restoredb")
    os.environ["QA_ORDER_VOLUME"]="restored-data"
    dc("up","-d","--no-deps","--force-recreate","--wait","orderdb")
    container=dc("ps","-q","orderdb")
    mounted=sp.check_output(["docker","inspect","--format",'{{range .Mounts}}{{.Name}} {{end}}',container],text=True)
    assert "restored-data" in mounted
    ready()
    assert_paid(oid,"after_promotion")
    rows=sql("order","SELECT payment_id,order_id,captured_amount FROM payment_db.payments ORDER BY payment_id")
    ledger=dc("exec","-T","mock","node","-e","""
        const db=new (require('node:sqlite').DatabaseSync)(process.env.QA_MOCK_DB,{readOnly:true})
        const rows=db.prepare("SELECT payload FROM ledger WHERE kind='intent'").all()
        console.log(rows.map(r=>JSON.parse(r.payload)).filter(p=>p.status==='succeeded')
          .map(p=>[p.metadata.payment_id,p.metadata.order_id,p.amount].join('\\t')).sort().join('\\n'))
    """)
    assert rows==ledger and len(rows.splitlines())==2, "Mock and payment ledger mismatch"
    print("Restored application and mock ledger agree")


def after_restore(oid):
    fixture("/tmp/client","cancel",oid)
    durable.drained(60)
    quantities("10:0")
    last=paid("restored_checkout")
    assert last!=oid
    assert_paid(last,"restored_checkout")
    wait_for(lambda: sql("order","SELECT COUNT(*) FROM order_inventory_actions")=="0")
    check("order","SELECT COUNT(*),SUM(captured_amount) FROM payment_db.payments WHERE status='captured'","3\t807")
    check("standby","SELECT COUNT(*),COUNT(restored_at) FROM coupon_redemptions","3\t2")
    check("order","SELECT COUNT(*) FROM orders WHERE status='cancelled'","2")
    check("order","SELECT COUNT(*) FROM order_coupon_releases","0")
    assert mongo("print(db.inventory_reservations.countDocuments({status:'released'}))")=="2"
    print("Recovery matrix passed")


if __name__ == "__main__":
    try:
        init()
        replicate()
        first=paid("before_promotion")
        failover(first)
        second=paid("after_promotion")
        power_loss(second)
        offline_storage()
        corruption()
        switch_to_restore(second)
        after_restore(second)
    finally:
        dc("down","--timeout","5")
