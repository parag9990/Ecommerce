"""Disposable crash test. Run from the repository root after building the local services."""
import os
from pathlib import Path
import secrets
import subprocess as sp
import tempfile
import time

here = Path(__file__).resolve().parent
project = "qa-coupon-" + secrets.token_hex(4)
os.environ["QA_KEY"] = secrets.token_hex(32)
base = ["docker", "compose", "-p", project, "-f", str(here / "compose.yml")]


def dc(*args, data=None, check=True):
    result = sp.run([*base, *args], input=data, text=True, capture_output=True, check=False)
    if check and result.returncode:
        raise RuntimeError(result.stderr[-500:] + result.stdout[-300:])
    return result.stdout.strip()


def sql(db, query):
    if db == "cms" and os.environ.get("QA_CMS_DB") == "standbydb":
        db = "standby"
    return dc("exec", "-T", db + "db", "sh", "-c",
              'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -NB "$MYSQL_DATABASE"', data=query)


def fixture(*args):
    return dc("exec", "-T", "fixture", *args)


def ready():
    fixture("sh", "-c", "for i in $(seq 1 40); do wget -qO- http://orders:8090/readyz >/dev/null && wget -qO- http://cms:8087/healthz >/dev/null && exit 0; sleep 1; done; exit 1")


def setup():
    print(project)
    with tempfile.TemporaryDirectory() as tmp:
        exe = tmp + "/client"
        sp.run(["go", "build", "-o", exe, str(here / "client.go")], cwd="backend",
               env=dict(os.environ, CGO_ENABLED="0", GOMAXPROCS="2"), check=True)
        dc("up", "-d", "--wait", "orderdb", "cmsdb", "fixture")
        dc("cp", exe, "fixture:/tmp/client")
    dc("cp", str(here / "fixture.cjs"), "fixture:/tmp/fixture.cjs")
    dc("exec", "-d", "fixture", "node", "/tmp/fixture.cjs")
    for db in ["order", "cms"]:
        files = sorted(Path(f"backend/services/{db}-service/migrations").glob("*.up.sql"))
        sql(db, "\n".join(p.read_text() for p in files))
        print(db, sql(db, "SELECT @@server_uuid; SHOW DATABASES"))
    sql("cms", "INSERT INTO coupons(coupon_id,seller_id,code,discount_type,discount_value,usage_limit,per_user_limit,status,created_by) VALUES ('coupon_qa_crash','seller_1','CRASHQA','fixed',299,1,1,'active','qa')")
    dc("up", "-d", "orders", "cms")
    ready()


def check(db, query, expected):
    actual = sql(db, query)
    print(db, actual)
    assert actual == expected, (query, expected, actual)


def kill(service):
    ident = dc("ps", "-q", service)
    sp.run(["docker", "kill", "--signal=KILL", ident], check=True, stdout=sp.DEVNULL)
    code = sp.check_output(["docker", "inspect", "-f", "{{.State.ExitCode}}", ident], text=True).strip()
    print("SIGKILL", service, code)
    assert code == "137"


def restart(*services):
    dc("start", *services)
    ready()


def interrupt(action, *args):
    ident = dc("ps", "-q", "fixture")
    fixture("touch", "/tmp/" + action)
    proc = sp.Popen(["docker", "exec", ident, "/tmp/client", *args], stdout=sp.PIPE, text=True)
    sp.run(["docker", "exec", ident, "sh", "-c", f"until test -e /tmp/{action}.held; do sleep .03; done"], check=True, timeout=12)
    kill("orders")
    out = proc.communicate(timeout=20)[0]
    print("interrupted", out[:130])
    assert proc.returncode != 0


def drained(timeout=145):
    end = time.monotonic() + timeout
    while sql("order", "SELECT COUNT(*) FROM order_coupon_releases") != "0":
        assert time.monotonic() < end, "release queue not drained"
        time.sleep(3)
    check("cms", "SELECT COUNT(*) FROM coupon_redemptions WHERE restored_at IS NULL", "0")


def test():
    interrupt("redemptions", "attempt_interrupted")
    check("order", "SELECT COUNT(*) FROM orders", "0")
    check("order", "SELECT COUNT(*) FROM order_coupon_releases WHERE ready=0", "1")
    check("cms", "SELECT COUNT(*) FROM coupon_redemptions WHERE restored_at IS NULL", "1")
    restart("orders")
    print("Waiting for normal two-minute recovery deadline")
    drained()
    check("order", "SELECT status FROM order_idempotency_keys WHERE idempotency_key='attempt_interrupted'", "failed")
    replay = dc("exec", "-T", "fixture", "/tmp/client", "attempt_interrupted", check=False)
    assert "FailedPrecondition" in replay, replay
    order = fixture("/tmp/client", "attempt_baseline")
    print("paid", order)
    kill("orders")
    restart("orders")
    assert fixture("/tmp/client", "attempt_baseline") == order
    check("order", "SELECT CONCAT(status,':',total_amount,':',payment_id IS NULL) FROM orders", "paid:0:1")
    check("cms", "SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL", order)
    interrupt("restore", "cancel", order)
    check("order", "SELECT status FROM orders", "cancelled")
    check("order", "SELECT COUNT(*) FROM order_coupon_releases WHERE ready=1", "1")
    check("cms", "SELECT COUNT(*) FROM coupon_redemptions WHERE restored_at IS NULL", "0")
    restart("orders")
    drained(40)
    other = fixture("/tmp/client", "attempt_reuse")
    assert order != other
    kill("cms")
    fixture("/tmp/client", "cancel", other)
    check("order", "SELECT COUNT(*) FROM order_coupon_releases WHERE ready=1", "1")
    kill("orders")
    restart("cms", "orders")
    drained(40)
    check("order", "SELECT COUNT(*) FROM orders WHERE status='cancelled'", "2")
    check("order", "SELECT COUNT(*) FROM order_idempotency_keys WHERE status='completed'", "2")
    check("cms", "SELECT COUNT(*) FROM coupon_redemptions WHERE restored_at IS NOT NULL", "3")
    check("cms", "SELECT COUNT(*) FROM coupon_order_fences WHERE released=1", "3")
    check("order", "SELECT COUNT(*) FROM order_status_history", "6")
    check("order", "SELECT COUNT(*) FROM order_outbox_events", "6")
    for event in ("OrderCreated", "OrderPaid", "OrderCancelled"):
        check("order", f"SELECT COUNT(DISTINCT aggregate_id) FROM order_outbox_events WHERE event_type='{event}'", "2")
    for oid in (order, other):
        check("cms", f"SELECT COUNT(*) FROM coupon_redemptions WHERE order_id='{oid}' AND discount_amount=299 AND restored_at IS NOT NULL", "1")
    print("Crash recovery passed")


if __name__ == "__main__":
    try:
        setup()
        test()
    finally:
        dc("down", "--timeout", "3")
