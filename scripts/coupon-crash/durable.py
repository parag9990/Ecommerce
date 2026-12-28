"""Crash only disposable containers. Never target the main Compose project."""
from run import dc, fixture, sql, check, here, base, setup, ready, sp, time, kill, drained

base.extend(["-f", str(here / "durable.yml")])


def mongo(js):
    return dc("exec", "-T", "mongo", "mongosh", "--quiet", "product_db", "--eval", js)


def stock():
    print(mongo("""const v=db.products.findOne().variants[0];
    print(v.stock_quantity,v.reserved_quantity,db.inventory_reservations.find().toArray().map(r=>r.status))"""))


def wait_for(test, timeout=60):
    deadline = time.monotonic() + timeout
    while not test():
        if time.monotonic() > deadline:
            raise TimeoutError("Condition did not converge")
        time.sleep(2)


def init():
    setup()
    sql("cms", "UPDATE coupons SET discount_value=30")
    sql("order", "\n".join(p.read_text() for p in sorted((here.parent.parent / "backend/services/payment-service/migrations").glob("*.up.sql"))))
    dc("up", "-d", "mongo", "payments", "mock")
    wait_for(lambda: dc("exec", "-T", "mongo", "mongosh", "--quiet", "--eval", "print(db.hello().ok)", check=False) == "1")
    mongo("rs.initiate({_id:'rs0',members:[{_id:0,host:'mongo:27017'}]})")
    wait_for(lambda: mongo("print(db.hello().isWritablePrimary)") == "true")
    dc("up", "-d", "products")
    fixture("sh", "-c", "for i in $(seq 1 20); do wget -qO- http://products:8082/readyz && wget -qO- http://payments:8080/healthz && exit 0; sleep 1; done; exit 1")
    mongo("""db.products.insertOne({_id:'prod_1',seller_id:'seller_1',title:'Crash QA Shirt',category_id:'cat_1',
    slug:'qa-shirt',status:'published',created_at:new Date(),updated_at:new Date(),
    images:[{image_id:'img_1',url:'https://cdn.test/shirt.jpg',position:1,status:'active',is_primary:true}],
    variants:[{variant_id:'var_1',sku:'SKU-1',status:'active',stock_quantity:10,reserved_quantity:0,price:{amount:299,currency:'INR'}}]})""")
    stock()


def db_restart(*names):
    dc("up", "-d", "--no-deps", "--wait", *names)
    for name in names:
        db = name.removesuffix("db")
        assert sql(db, "SELECT @@server_uuid") == servers[db]
        print(name, "recovered original storage")


def host_loss():
    # Abruptly stop every process in the isolated deployment. Docker's
    # storage and the host kernel stay up, just as with persistent disks.
    names = dc("ps", "--services", "--status", "running").splitlines()
    assert set(names) == {"cmsdb", "orderdb", "mongo", "orders", "products", "payments", "mock", "cms", "fixture"}, names
    dc("kill", "-s", "SIGKILL")
    states = dc("ps", "-a", "--format", "{{.Service}} {{.ExitCode}}")
    print(states)
    assert len(states.splitlines()) == len(names)
    assert all(line.endswith(" 137") for line in states.splitlines())
    db_restart("orderdb", "cmsdb")
    dc("start", "mongo", "fixture")
    wait_for(lambda: dc("exec", "-T", "mongo", "mongosh", "--quiet", "--eval", "print(db.hello().isWritablePrimary)", check=False) == "true")
    dc("exec", "-d", "fixture", "node", "/tmp/fixture.cjs")
    dc("start", "products", "orders", "cms", "payments")
    dc("start", "mock")
    ready()


def paid(key):
    oid = fixture("/tmp/client", key)
    print("checkout", oid)
    wait_for(lambda: sql("order", f"SELECT status FROM orders WHERE order_id='{oid}'") == "paid")
    assert fixture("/tmp/client", key) == oid
    check("order", f"""SELECT COUNT(*) FROM orders o JOIN payment_db.payments p
        ON BINARY p.order_id=BINARY o.order_id AND BINARY p.payment_id=BINARY o.payment_id
        WHERE o.order_id='{oid}' AND o.total_amount=269 AND o.discount_amount=30
        AND p.status='captured' AND p.captured_amount=269""", "1")
    check("cms", "SELECT order_id FROM coupon_redemptions WHERE restored_at IS NULL", oid)
    return oid


def quantities(expected):
    actual = mongo("""const v=db.products.findOne().variants[0];
        print(Number(v.stock_quantity)+":"+Number(v.reserved_quantity))""")
    print("stock:reserved", actual)
    assert actual == expected, (actual, expected)


def test():
    global servers
    servers = {db: sql(db, "SELECT @@server_uuid") for db in ("order", "cms")}
    assert servers["order"] != servers["cms"]
    oid = paid("attempt_paid")
    quantities("9:0")

    # Kill mysqld directly. Leave the clients alive with their existing pools.
    kill("orderdb")
    db_restart("orderdb")
    ready()
    assert paid("attempt_paid") == oid
    quantities("9:0")

    kill("cmsdb")
    fixture("/tmp/client", "cancel", oid)
    check("order", "SELECT COUNT(*) FROM order_coupon_releases WHERE ready=1", "1")
    check("order", "SELECT status FROM orders", "cancelled")
    db_restart("cmsdb")
    drained(75)
    quantities("10:0")

    # Simultaneous loss with an unacknowledged redemption and reserved stock.
    fixture("touch", "/tmp/redemptions")
    ident = dc("ps", "-q", "fixture")
    proc = sp.Popen(["docker", "exec", ident, "/tmp/client", "attempt_host_loss"], stdout=sp.PIPE)
    sp.run(["docker", "exec", ident, "sh", "-c", "until test -e /tmp/redemptions.held; do sleep .03; done"], check=True, timeout=20)
    host_loss()
    proc.communicate(timeout=15)
    assert proc.returncode != 0
    check("order", "SELECT COUNT(*) FROM orders", "1")
    check("order", "SELECT COUNT(*) FROM order_coupon_releases", "1")
    drained(155)
    check("order", "SELECT status FROM order_idempotency_keys WHERE idempotency_key='attempt_host_loss'", "failed")
    quantities("10:0")
    # Covered orders must commit inventory without a payment callback.
    sql("cms", "UPDATE coupons SET discount_value=299")
    free = fixture("/tmp/client", "attempt_free")
    check("order", f"SELECT COUNT(*) FROM orders WHERE order_id='{free}' AND status='paid' AND total_amount=0 AND payment_id IS NULL", "1")
    check("order", "SELECT COUNT(*) FROM payment_db.payments", "1")
    quantities("9:0")
    kill("products")
    fixture("/tmp/client", "cancel", free)
    check("order", "SELECT COUNT(*) FROM order_inventory_actions WHERE action='cancel'", "1")
    dc("start", "products")
    wait_for(lambda: sql("order", "SELECT COUNT(*) FROM order_inventory_actions") == "0")
    quantities("10:0")
    fixture("/tmp/client", "cancel", free)
    quantities("10:0")
    sql("cms", "UPDATE coupons SET discount_value=30")
    second = paid("attempt_after")
    assert second != oid
    quantities("9:0")
    check("order", "SELECT COUNT(*) FROM payment_db.payments WHERE status='captured' AND captured_amount=269", "2")
    check("order", "SELECT COUNT(*) FROM order_outbox_events WHERE event_type='OrderPaid'", "3")
    check("cms", "SELECT COUNT(*) FROM coupon_redemptions WHERE restored_at IS NOT NULL", "3")
    check("order", "SELECT COUNT(*) FROM order_coupon_releases", "0")
    wait_for(lambda: sql("order", "SELECT COUNT(*) FROM order_inventory_actions") == "0")
    check("order", "SELECT COUNT(*) FROM orders", "3")
    assert mongo("print(db.inventory_reservations.countDocuments({status:'released'}))") == "3"
    assert mongo("print(db.inventory_reservations.countDocuments({status:'committed'}))") == "1"
    stock()
    print("Database and host recovery passed")


if __name__ == "__main__":
    try:
        init()
        test()
    finally:
        print(dc("ps", "-a", "--format", "{{.Service}} {{.Status}}"))
        dc("down", "--timeout", "5")
