# Coupon crash recovery

Run `python3 scripts/coupon-crash/run.py` from the repository root on Linux with Docker Desktop, Compose and the Go workspace available. Use the current locally built `ecommerce-local-order-service` and `ecommerce-local-cms-service` images. The suite also uses mysql:8.4 and node:24-alpine. Allow several minutes for startup and the unmodified two-minute pending checkout deadline.

The runner creates a random Compose project on an internal network with no published ports. Two MySQL processes initialize independent empty schemas from the service migrations. Their data lives in temporary memory filesystems. The runner targets only the project's own Order and CMS containers with SIGKILL and checks exit code 137. Its final cleanup stops that project. Do not point these services at persistent data.

The Go driver calls Order over gRPC as a disposable buyer. A Node fixture supplies cart, product and inventory responses and forwards real coupon requests to CMS. A selected successful CMS response is held until Order dies. This reproduces a lost acknowledgement after a committed write. All orders use a full discount. Kafka publishing is disabled and the suite checks persisted outbox rows directly.

The assertions cover an interrupted redemption, retrying the abandoned checkout key, replaying a committed order after restart, an interrupted restoration and cancellation while CMS is down. The suite checks coupon usage, release records, checkout states, order history and outbox events. Browser flows and real inventory expiration need their own regression runs.

## MySQL and simulated host failure

Run `python3 -B scripts/coupon-crash/durable.py` from the repository root with current local Order, CMS, Product and Payment images. This additional suite uses the durable.yml override, mongo:8.0 and the existing loopback mock payment provider. Only the cart and payment provider use fixtures. The fixture proxy holds a successful CMS response for the interrupted checkout.

A random Compose project isolates the tests. The Order and Payment schemas share one disposable MySQL instance and CMS uses a second instance. Product uses a single-member MongoDB replica set. The override replaces both MySQL memory filesystems with named volumes. The suite kills each MySQL process separately, then kills all nine project containers during checkout. It starts them against the same disks and waits for the normal recovery deadline. The host kernel, Docker Desktop and storage stay online. This simulates losing all service processes at once. It does not simulate torn writes, a physical power cut or disk loss.

Assertions cover server identity, a single capture on replay, pending and restored coupons, stock and reservations, covered checkout, cancellation during a Product outage and reuse after recovery. The mock keeps provider state in memory. Payment Service retains capture records in MySQL. The suite does not request refunds. Order outbox delivery to Kafka is disabled. Cleanup stops only the temporary project and preserves its named volumes.

## Power loss, disk corruption and CMS failover

Run `python3 -B scripts/coupon-crash/resilience.py` with the same prerequisites as durable.py. This suite requires Compose support for !override and MySQL 8.4 binary logs. It starts a private test project. It does not publish ports, access host block devices or attach existing project volumes.

1. Seed a second CMS server from a consistent dump and source coordinates. Wait for both replication threads and the checkout position, kill the source, cancel during the outage and confirm the release is queued. Check the source is stopped before enabling writes on the standby and recreating CMS against it.
2. After checkout, start an uncommitted order and payment mutation, verify the transaction reached a named lock and kill the running test stack. Check a MEMORY probe vanished, InnoDB rolled back the changes and the capture, order, coupon and inventory survived.
3. Stop Order MySQL and make two independent cold copies through a read-only source mount. Change bytes in only the disposable payment tablespace clone. Require checksum failure and a MySQL corruption diagnosis. Boot the clean copy in isolation and run an extended table check before reconnecting the app to the restored volume.
4. Compare the mock SQLite ledger with Payment MySQL, replay checkout, cancel and reuse the coupon. Cleanup preserves named volumes. The old primary stays fenced until temporary containers are removed.

The promotion is orchestrated by the test after verifying catch-up. No quorum, automatic election or asynchronous lag tolerance is implied. The storage fault test assumes the current 16 KiB InnoDB test schema layout. The power simulation discards process memory while the Docker kernel and persistent storage stay online.

The mock provider now keeps intents and refunds in a dedicated QA volume. Its restart regression uses only an isolated loopback listener. Run it from the repository root with `docker run --rm --network none -v "$PWD/scripts:/qa:ro" node:24-alpine node --test /qa/coupon-crash/mock-restart.test.cjs`.

## Automatic election, replication lag and network partitions

Run `python3 -B scripts/coupon-crash/quorum.py` with the current local QA images and MySQL 8.4 Group Replication. Allow several minutes and enough Docker memory for four MySQL containers plus MongoDB. This script uses a random private Compose project. It creates three single-primary CMS group members. Orders and payments use separate schemas on a fourth database server. Product inventory and the mock ledger persist as in durable.py.

The runner holds a read lock on one secondary, checks that it lags while a single-use coupon is consumed, then releases the lock. It kills the first writer and separately disconnects the next writer's container network. MySQL elects successors. A QA monitor follows only a primary reported by at least two members and confirmed writable by its own local SQL probe. It recreates the CMS container against that writer and verifies queued cancellation recovery. Disconnected members must reject writes and rejoin read-only. This monitor uses Docker's local control plane. It does not install a cluster or a router in the normal stack.

The final case disconnects Order Service during mock capture, verifies a failed delivery remains in the Payment database, kills the mock and Payment Service, then checks replay after reconnect and restart. The assertions check payments, order event counts, reservations, active and restored coupons on every node, the provider ledger and empty queues. The clean regression creates three successful orders. The development run in the QA report includes one extra order used to reproduce the original failure.

The runner stops the disposable project on exit and retains its volumes. Avoid running any of these suites against existing application volumes.
