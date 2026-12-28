# Local Ecommerce QA

## Automatic failover, replication lag and network partitions · 22 December 2026

This run supersedes the earlier limits on automatic election, a stale replica and a live network split for CMS. MySQL 8.4 Group Replication ran in single-primary mode on three disposable nodes. A fourth MySQL process hosted Order and Payment schemas. The runner used real Product Service inventory, MongoDB, a scripted cart and a local mock payment ledger. No changes were made to production or to the normal stack's single-node topology.

### Election and consistency checks

| Fault | Observed result |
| --- | --- |
| Delayed secondary | A global read lock held back westdb. The primary and eastdb showed ord_a0fb85b70cbd0305d818440a72a403b0 while westdb showed zero redemptions and remained read-only. The competing request failed with coupon unavailable. Payment count was one. The secondary showed the redemption 0.4 seconds after unlocking, including polling time. |
| Primary process crash | Docker confirmed exit 137 on cmsdb. Cancellation left one pending release. MySQL elected eastdb and the QA monitor rerouted CMS. Fault to CMS readiness took 31.7 seconds. Stock returned to ten. The original primary rejoined read-only and all nodes agreed on restoration. |
| Live primary partition | After checkout ord_5dfd75bdf533e92e94e4b84455ed4dd2 the runner disconnected eastdb from the project network. The remaining majority elected cmsdb. Fault to CMS readiness took 34.7 seconds. The isolated node reported super_read_only and refused an attempted coupon change with MySQL error 1290. After reconnect and restart it rejoined read-only with the original discount of 30. All nodes showed both redemptions restored. |
| Order Service disconnected during capture | Before the fix, the mock and Payment Service recorded 269 for ord_8892c619bec85a5414605d341cb65bc2. After network recovery Order still showed pending_payment and MongoDB still held one reservation. Payment logs confirmed a failed event delivery. |
| Repeat with process loss | For ord_8d230e2b36e6ade8e338ef2b257cf1bc the test observed a pending order, captured payment and one queued notification. After a failed retry the runner killed both the provider and Payment Service. The queue row survived. After reconnection and restart the worker applied the original event and checkout replay returned the same paid order without intervention. |

### Payment delivery fix

Payment Service had committed the webhook and logged a failed HTTP publish without retaining work to retry. A duplicate webhook could not recreate the event because payment status had already changed. Migration 006 adds payment_order_outbox. Payment Service now enqueues terminal order events in the payment transaction, tries immediate delivery, and deletes the event after acceptance. A background worker retries with the original event ID and increasing delays. Delivery is at least once. The recipient handles repeated events idempotently.

The failed pre-fix order in the disposable database was repaired by explicitly enqueuing its confirmed stored webhook once. The subsequent test used an entirely new order and required no repair. Migration 006 does not replay historical events automatically. Existing installations with previously lost callbacks need separate reconciliation.

### Final isolated records

Four orders matched four distinct 269-unit captures and four paid outbox events. Payment MySQL and the mock ledger agreed on all four order IDs and amounts, totaling 1,076 INR minor units. Three orders were cancelled, one was paid and four capture webhooks were processed. Every CMS member reported three restored uses and the same single active order. MongoDB showed three released reservations, one committed reservation, nine units on hand and zero reserved. The coupon release, inventory action and payment delivery queues were empty. Cancellation and refund approval remain separate.

### Coverage and reproducibility

The automated application reroute uses a test-only monitor polling members through the Docker control plane. It requires two agreeing votes and a writable elected primary. The measured times include recreating CMS and waiting for readiness. They are single observations. This run did not test total quorum loss, simultaneous lag during election, cross-host infrastructure or automatic failover of the Order, Payment or MongoDB databases.

The suite was developed and run in stages. The initial MySQL initialization rejected plugin options before the plugin loaded. The runner now uses deferred plugin options, verifies member settings and configures recovery on the group channel. Run `python3 -B scripts/coupon-crash/quorum.py` with current local images to repeat the fixed cases. A fresh run omits the extra pre-fix reproduction order. The isolated project was stopped and its volumes preserved.

Modified files include scripts/coupon-crash/{README.md,group.cnf,quorum.yml,quorum.py} and Payment Service cmd/server/main.go, internal/domain/{webhook_event.go,order_result_test.go}, internal/events/order_delivery.go, internal/repository/mysql_payment_repository.go and migrations/006_order_event_outbox up and down.

### Normal stack regression

Payment Service passed its race suite. The full Go suite passed with 130 passing package results including cached tests. Git whitespace checks passed. The normal QA stack was rebuilt with `python3 scripts/mode.py qa`. Payment migration version 6 reported dirty flag 0.

Playwright drove installed Chrome through a disposable buyer checkout, paid order history, cancellation and reload. Order ord_828d749fabe7eccd50edf2cf36dfd14f persisted as cancelled. MySQL confirmed a mock capture of 269, a restored 30-unit discount and all three recovery queues empty. MongoDB showed the reservation released, four units on hand and zero reserved. No new screenshots were captured.

All 26 normal containers were healthy. [User](http://localhost:3000), [Seller](http://localhost:3001), [Analytics](http://localhost:3002), [Admin](http://localhost:3003), [gateway](http://localhost:8080/health/ready) and [Payment](http://localhost:8091/healthz) returned HTTP 200. The normal stack remains running.

## Power loss simulation, corrupted storage and CMS failover · 22 December 2026

The recovery matrix passed using a new private Compose project, two CMS MySQL nodes, Order and Payment schemas on another MySQL server, real Product Service inventory in MongoDB and the loopback payment mock. The cart was scripted. All destructive fault injection targeted disposable containers or an isolated copy of disposable data. The normal project did not participate in the faults.

### Bug reproduced and fixed

The mock provider stored intents and refunds only in process memory. Killing it before capture caused a same-key replay to generate a different intent ID. The new regression test failed on that ID comparison. The provider now persists intent and refund data in a dedicated SQLite volume, resumes pending captures with the same event ID and updates the refunded amount and refund record together. It rejects conflicting amounts for reused keys. The isolated Node regression then passed after kills before capture and after refund. It observed one capture event, the same intent and refund IDs on replay and HTTP 409 on changed amounts. The new ledger covers new activity. It cannot reconstruct provider records already lost before the fix.

### Executed failure matrix

| Scenario | Observed evidence |
| --- | --- |
| Two-node MySQL replication | Seeded a read-only CMS standby from a consistent dump, verified both replication threads and waited for source position binlog.000002 at 21641. The standby held the active redemption for ord_d8b04b4b3f4c160e1848384194422ca0. |
| Primary failure and promotion | The CMS primary exited 137. Cancellation persisted with one pending release. After confirming the old primary was stopped, the runner promoted the synchronized replica and redirected CMS. The queue drained, coupon use was restored and stock returned to ten. Checkout ord_f70cc3dd9f1fcd0418314e317141e379 then used the coupon. |
| Simulated power loss | Confirmed InnoDB commit flush and binary log sync both set to 1. Opened an uncommitted order cancellation and refund mutation. Killed all nine running test containers while the transaction was open. The MEMORY table lost its row and InnoDB rolled back the cancellation and refund. The original paid order, 269-unit capture, single paid event, active coupon and committed reservation survived. Stock was nine with none reserved. |
| Physical corruption of an offline copy | Stopped Order MySQL and mounted its data read-only in a copy container. Verified both cold copies against the original checksums. Modified bytes at offset 65736 in the disposable copy of payment_db/payments.ibd. Its checksum failed, the orders file and original stayed intact, and MySQL diagnosed corruption. |
| Restore and application replay | Booted the clean copy separately. Extended CHECK TABLE returned OK. Two captures totaled 538 INR minor units with zero refunded. Both queues were empty. Switched the isolated app to the restored volume and verified the mount. Same-key checkout returned the original order. The mock ledger matched Payment MySQL by order ID, payment ID and amount. |
| Post-restore writes | Cancellation returned stock to ten and freed the coupon. New checkout ord_0dbbc83834edcab8b1d46d5f584d934d succeeded. Final checks found three captures totaling 807, two cancelled orders, one paid order, two restored redemptions and one active use, two released reservations and one committed reservation. Nine units remained on hand with zero reserved and both queues empty. Captured cancellations require separate refund approval. |

### Chrome and final checks

Started the normal stack with `python3 scripts/mode.py qa`. Playwright drove installed Chrome through signup, checkout, mock confirmation, paid history, cancellation and reload. For ord_7dffdbdd87a303661a858f6e639c39c4, the mock and Payment MySQL agreed on pay_9b28922809e5f33367f0a8a85bab6fb9 and 269 captured after a 30-unit discount. SQL confirmed cancellation, restoration and empty queues. MongoDB showed a released reservation and four units on hand with zero reserved. No real payment or refund was made. No new screenshots were captured.

All 26 normal containers were healthy. [User](http://localhost:3000), [Seller](http://localhost:3001), [Analytics](http://localhost:3002), [Admin](http://localhost:3003), [gateway](http://localhost:8080/health/ready), [Order](http://localhost:8090/readyz), [CMS](http://localhost:8087/healthz), [Product](http://localhost:8082/readyz) and [Payment](http://localhost:8091/healthz) returned HTTP 200. The normal QA stack remains running. The isolated project was stopped and its named volumes preserved.

### Scope and reproduction

The test simulated a power interruption by losing volatile memory and all service processes. The Docker host kernel and storage stayed online. Physical power cuts, lost controller writes, arbitrary bad sectors, network partitions, automatic election, promotion with replication lag and multi-node MongoDB failover remain untested. The tested failover was a scripted promotion of a caught-up CMS standby. Recovery used a verified cold copy with no intervening writes. Kafka delivery remained disabled in the isolated project.

The new runner was exercised in stages during development. Run `python3 -B scripts/coupon-crash/resilience.py` from the root to repeat the sequence. The standalone mock regression ran inside a network-isolated Node 24 container. Node syntax, Python parsing and git whitespace checks passed. Changed files include compose.qa.yml, scripts/mock-payment.cjs and scripts/coupon-crash/{README.md,durable.yml,run.py,resilience.py,resilience.yml,mock-restart.test.cjs}.

## MySQL crashes, simulated host loss and inventory recovery · 22 December 2026

This run supersedes the earlier limitations on MySQL process crashes, simultaneous service loss and fixture inventory. The isolated project ran two MySQL 8.4 processes on separate persistent volumes. Order and Payment used separate schemas on one server. CMS used the other. Product Service used MongoDB 8.0 with a single-member replica set. Payment Service received signed capture webhooks from the local mock. The cart was scripted. No real charges were made.

### Reproduced failures and fixes

* Cancelling an unfulfilled captured order restored the coupon but left nine of ten units in stock and the reservation committed. A covered order reached paid with one unit still reserved, even after cancellation. Both inconsistencies survived killing and restarting all nine containers.
* Order migration 007 links abandoned coupon attempts to their inventory reservations and creates a durable inventory action queue. Paid orders, including covered orders, queue a commit. Cancellation supersedes pending commits. A conditional acknowledgement prevents an old response from removing newer work. The worker retries failed deliveries. The coupon worker releases the reservation if checkout dies before the order is persisted.
* Product Service checks the cancelled order ID against the reservation. A MongoDB transaction changes committed inventory to released and increments each SKU once. Ordinary release requests still cannot reverse committed stock. The fix applies to new transitions. No historical inventory was rewritten.
* Two test setup issues were corrected. MongoDB requires image positions starting at one. The cross-schema verification query now compares identifiers byte-for-byte because the Order and Payment schema collations differ. After correcting the query, the test replayed the initial checkout key and verified one payment.

### Executed failure matrix

| Test | Observed result |
| --- | --- |
| Paid checkout and Order MySQL SIGKILL | The mock captured 269 INR minor units after a 30-unit discount on 299. MySQL exited 137. On restart the server UUID was unchanged. Same-key replay returned ord_34a8f79ed76f2b99a891e34e8739f81b with one capture and one active redemption. Stock stayed at nine with zero reserved. |
| CMS MySQL SIGKILL before cancellation | MySQL exited 137. Cancellation committed and one release remained queued. After restart the same server UUID returned, the queue drained, coupon usage returned to zero and stock returned to ten. |
| Simultaneous loss during the next checkout | A proxy held a successful redemption response. Docker killed all nine project containers, including both MySQL processes and MongoDB. All exited 137. On restart the first capture and cancellation persisted, and the interrupted attempt had a reserved unit and a pending release but no second order. The worker closed the attempt as failed, freed the coupon and restored stock to ten at the normal two-minute deadline. |
| Fully covered order and Product outage | ord_75bfadd0f395d753bb363b7c8ccbb93c reached paid with zero total and no payment. Stock was nine with zero reserved. Product was killed before cancellation. One pending inventory action survived. After restart stock returned to ten. A repeat cancellation left ten. |
| Coupon reuse after recovery | ord_a5efa4a0e8b289b1d4f5eec43edd285c was paid with a second capture of 269. The final inventory was nine on hand and zero reserved. |

Final isolated checks found three completed checkout keys and one failed attempt, two cancelled orders and one paid order, two captured payments, three paid outbox events, three released reservations and one committed reservation. Four redemption rows included three restorations and one active use. Both queues were empty. Cancellation leaves a captured payment intact pending separate refund approval.

The simulation stopped every process in the disposable stack. The host kernel and storage stayed online. Physical power loss, disk corruption, multi-node failover, Kafka delivery and recovery of the mock provider's in-memory ledger were outside this run. Capture persistence was checked in Payment Service MySQL. The disposable containers were stopped and their volumes preserved.

### Regression and files

The full Go suite passed with 130 passing package results including cached results. Order and Product race tests passed with 19 passing package results. The additional cancellation HTTP contract test passed under the race detector. The new repository tests cover retry after an inventory delivery failure and the Product tests reject a mismatched cancellation identity. Git whitespace checks passed.

Files changed include Order Service cmd/server/main.go, internal/clients/http_clients.go and its test, internal/repository/mysql_coupon.go, mysql_inventory_actions.go, mysql_order_repository.go and its test, migrations/007_inventory_recovery up and down, Product Service internal/repository/mongo_inventory_repository.go, internal/transport/dto/inventory.go, internal/usecase/inventory_service.go and its test, scripts/coupon-crash/{run.py,durable.py,durable.yml,README.md} and this report. Run the new suite with `python3 -B scripts/coupon-crash/durable.py` from the repository root after building the local images.

### Normal QA stack and Chrome

The normal stack was stopped when work resumed. Started it with `python3 scripts/mode.py qa` and confirmed Order migration version 7 with dirty flag 0. User App Vitest passed all 41 tests in 22 files. Playwright used installed Google Chrome, two new disposable buyers and listing QA1797917744865.

* QA22131222 discounted 299 to 269. The mock captured 269 once for ord_f620143ffcf05a54f1585a4a081d9fac. Order history showed paid and cancellation persisted after reload.
* QAFREE120000 covered all 299 for ord_7ac4fe1177119e7815d0c4f5af12bad1. No payment was created. The paid order was cancelled and reloaded.
* MySQL confirmed both cancellations, both restored redemptions and empty coupon and inventory queues. MongoDB showed a commit timestamp and a final released status with reason order_cancelled on both reservations. Stock was four with zero reserved before and after the two flows. No new screenshots were captured.

All 26 normal containers were healthy. [User](http://localhost:3000), [Seller](http://localhost:3001), [Analytics](http://localhost:3002), [Admin](http://localhost:3003), [gateway](http://localhost:8080/health/ready), [Order](http://localhost:8090/readyz), [CMS](http://localhost:8087/healthz), [Product](http://localhost:8082/readyz) and [Payment](http://localhost:8091/healthz) returned HTTP 200. The stack was left running.

## Separate MySQL instances and crash recovery · 22 December 2026

This run supersedes the earlier limitation on testing separate database servers and actual service crashes. The normal local stack stayed online. No existing databases or volumes were removed.

### Failure reproduced and fixed

Killing Order Service after CMS committed a redemption left an unbound checkout key in `processing` indefinitely. The previous worker restored the coupon and deleted the recovery row without closing the checkout. The failing run advanced the disposable row's deadline to isolate this behavior. It observed zero active redemptions and an empty queue, but the key was still processing.

Order migration 006 adds a nullable claim ID. Checkout now prepares recovery only for the matching buyer, key and request hash on an unbound processing claim. After CMS confirms release, the worker marks only that linked, still-unbound claim failed before removing the recovery record. A retry can repeat these writes safely. Cancellation records have no claim ID and leave completed checkouts intact. The migration applied cleanly to the local stack, and the rebuilt service passed readiness. Pre-migration recovery rows lack a claim link and cannot retroactively identify abandoned attempts. The local release queue was empty.

### Executed crash matrix

Ran `python3 scripts/coupon-crash/run.py` on an isolated Compose network with two MySQL 8.4 instances. Order server UUID was `64351283-fdcf-11f1-888a-8e7f5ce3f095` and CMS server UUID was `647fe94f-fdcf-11f1-9e9f-02ebd065a3a1`. Each server listed only its own application schema plus MySQL system schemas. A real gRPC client called the built Order Service. A proxy forwarded coupon requests to the built CMS and held selected successful responses after commit. Docker confirmed exit code 137 for four Order Service kills and one CMS kill. The fixed run used the normal two-minute deadline without changing timestamps.

| Fault | Verified result |
| --- | --- |
| Order killed before redemption acknowledgement | One active redemption, one pending marker, zero orders. Restart restored quota, cleared the queue and failed the abandoned claim. Same-key retry returned FailedPrecondition. |
| Order killed after successful settlement | Same-key replay returned the original paid order ord_699961ceb52728ebe04bc46c6e373843 with zero total, null payment ID and exactly one active CMS redemption. |
| Order killed before restoration acknowledgement | Cancellation and its retry marker persisted. CMS already showed zero active redemptions. Restart cleared the marker and the next checkout used the restored quota. |
| CMS killed before cancellation, then Order killed with release pending | Cancellation persisted with one queued release. Restarting both services drained the queue and restored quota. |

Final checks passed with two cancelled orders, two completed checkout keys, three restored redemption rows including the abandoned attempt, three released CMS records, zero active uses and zero queued releases. Each cancelled order had exactly one restored 299-unit discount in CMS. Six history entries and six outbox records persisted, with creation, payment and cancellation events for both distinct orders.

The isolated suite used disposable cart, product and inventory fixtures and fully discounted orders. It checked outbox persistence with Kafka publication disabled. It did not test database process crashes, host failure, external payment processing or real inventory expiry. Temporary test containers and their in-memory databases were cleaned up.

### Regression and files

Order Service passed `go test -race ./...`. The repository race suite passed again with a new test rejecting redemption without a matching live claim. `make test-go` passed with 130 package results including cached tests. `git diff --check` passed.

Changed files in this pass include Order Service migrations/006_coupon_release_claim up and down, internal/repository/mysql_coupon.go, mysql_order_repository.go and mysql_order_repository_test.go, scripts/coupon-crash/{README.md,compose.yml,client.go,fixture.cjs,run.py} and this report.

On the normal local stack, scripts/coupon-race.cjs ran two installed Chrome buyers against QAFREE120000. Checkout returned 200 and 422. The winner cancelled and the other buyer retried successfully and cancelled. SQL confirmed ord_d2afbe8e54a4ed97d9bd34c548884852 and ord_b82e604d14830802feeecbb313651277 were cancelled with zero totals and null payment IDs, both redemptions were restored and no release remained. No screenshots were captured.

All 26 running local containers were healthy. [User](http://localhost:3000), [Seller](http://localhost:3001), [Analytics](http://localhost:3002), [Admin](http://localhost:3003), [gateway](http://localhost:8080/health/ready), [Order](http://localhost:8090/readyz) and [CMS](http://localhost:8087/healthz) returned HTTP 200. The normal stack remains running.

## Address edits and independent coupon storage · 22 December 2026

This run supersedes the shared MySQL requirement and intermittent address finding below. All changes and tests were local on dev. Existing data and volumes were preserved.

### Findings and fixes

* MySQL rounded a creation time of 05:37:03.800 to 05:37:04 in a whole-second timestamp column. An edit at 05:37:03.930 then failed the audit time ordering rule. The original HTTP 400 lacked fractional timing, so that specific request cannot be conclusively attributed. User Service now truncates address audit times to whole UTC seconds before binding them.
* Order Service now uses the internal CMS HTTP API for pricing, redemption and restoration. CMS serializes redemption against the coupon and locks a buyer-bound order record for both operations. A completed restore blocks late redemption. Order Service has no remaining references to cms_db or coupon_redemptions.
* Before redemption, Order Service writes a recovery record. Successful checkout removes it in the order transaction. Cancellation queues restoration in the cancellation transaction. Failed checkouts and cancellations attempt immediate release. A worker polls every five seconds, retries failures after 15 seconds and recovers abandoned pending checkouts after two minutes. During CMS outages quota may remain occupied until recovery. CMS must be reachable through ORDER_CMS_URL with matching internal authentication where configured.
* Applied Order migration 005 and CMS migration 012. Both migration tables reported clean. Rebuilt User, CMS and Order services. Compose still hosts both schemas on one MySQL instance. Separate physical database hosts and an actual process crash were not tested.

### Executed checks

| Check | Result |
| --- | --- |
| Address regression | TestAddressInsertDoesNotRoundIntoFuture failed before the fix. User Service tests passed afterward. Installed Chrome with QA_RAPID_ADDRESS=1 returned HTTP 200 for ten successive PATCH requests and retained the last street after reload. |
| Two Chrome buyers | First attempt timed out filling a login field during setup under memory pressure. Rerun of scripts/coupon-race.cjs on QA1797917744865 and QAFREE120000 returned 200 and 422 FAILED_PRECONDITION. Cancellation released the coupon and the other buyer retried successfully with 200. Both cancellations persisted after reload. |
| Persisted orders | ord_6f20795bf7eb468d744d0bcea0d6917d and ord_5c8c87522bee2c5f5e8c7ad87abb6179 were cancelled with zero totals, null payment IDs and restored redemption timestamps. |
| Same buyer contention | python3 scripts/coupon-recovery-qa.py coupon_qa_sep12 returned one 201 and seven 412 responses. Exact replay, double restoration, restore before redemption (late request returned 409), and fresh reuse passed. All four redemption records across both tests were restored. |
| Recovery | Inserted an expired pending record for disposable ord_qa_recover12001. Worker set the CMS release flag and cleared the queue. Final pending count was zero. Repository test also simulated a lost response and failed first restoration followed by retry. |
| Regression | make test-go passed with 130 passing package results including cached results. Order and CMS go test -race ./... passed. User App Vitest passed 41 tests in 22 files. Chrome checkout-mock.cjs passed payment confirmation, automatic confirmation, covered checkout, failure screen, history and cancellation. git diff --check passed. |

All 26 local containers were healthy. [User](http://localhost:3000), [Seller](http://localhost:3001), [Analytics](http://localhost:3002), [Admin](http://localhost:3003) and [gateway readiness](http://localhost:8080/health/ready) returned HTTP 200. Left the apps running. This pass checked reachability only for the other three frontends. No new screenshots or real payments.

### Files touched in this pass

* User Service internal/repository/mysql_address_repository.go and its test, scripts/buyer-qa.cjs
* Order Service cmd/server/main.go, internal/repository/mysql_coupon.go, mysql_order_repository.go and its test, internal/usecase/coupon.go and its test, migrations/005_coupon_releases up and down
* CMS internal/repository/mysql_coupon_repository.go, internal/usecase/coupon.go and its test, internal/transport/http/handler.go and coupon_test.go, migrations/012_coupon_release_fences up and down
* scripts/coupon-recovery-qa.py and this report

## Refunds, concurrency and zero-total orders · 22 December 2026

The earlier limitations on partial refunds, concurrent use, zero totals and coupon restoration are superseded by this run. Checkout and cancellation were exercised in installed Google Chrome using disposable buyers, Mailpit and seller listing QA1797917744865. The local mock had stopped. It was restarted and checked on payment-service loopback before creating a new capture. No real money was used.

### Persisted results

| Test | Executed result |
| --- | --- |
| Partial refund | [Order ord_9db9833e79dfa08223c5cf91c304cb8f](http://localhost:3003/admin/orders/ord_9db9833e79dfa08223c5cf91c304cb8f) captured ₹2.99. A local finance fixture requested ₹1.00 through Payment Service and a different admin approved via login OTP and Chrome. Refund rfnd_90177499d6fe7a1496c72e9e2a0b59bc succeeded. MySQL showed 100 of 299 minor units refunded and Chrome verified partially_refunded. |
| Duplicate and excessive refunds | Replaying the same key returned HTTP 200 and the same refund ID. A ₹2.00 request against the remaining ₹1.99 returned 409. The exact remaining ₹1.99 was requested and approved in Chrome as rfnd_a5818c8ea7a3e803b34536a8d45b8e1c. MySQL showed two succeeded rows totaling 299 and payment status refunded. |
| Last use under contention | scripts/coupon-race.cjs held both independent Chrome checkout requests until both buyers had previewed QAFREE1797917744865. The one-use coupon yielded one 200 and one 422 FAILED_PRECONDITION. The winner was ord_62594bdd110cfc0bb7b6f6d2655e03ee. |
| Restoration | After cancelling the winner and reloading the detail page, the other buyer retried and placed ord_96a0834d63a7e4eebc9ecac429b43c09. The second cancellation also persisted. The database showed exactly two orders and two restored redemption rows. |
| No-charge checkout | Each order had 299 subtotal, 299 discount, zero total, null payment ID and no payment rows. Chrome showed order confirmation without a payment intent. The order outbox contained two each of OrderCreated, OrderPaid and OrderCancelled. |

### Changes and constraints

* CMS migration 011 adds restored_at and an index. It ran on the existing database with version 11 clean. CMS coupon and campaign usage queries exclude restored records. Earlier cancellations were not backfilled.
* Order Service uses CMS for the price quote. The checkout transaction locks the CMS coupon row, checks global and per-user counts, then commits the redemption together with order, history, outbox and idempotency binding. Cancellation marks restoration in its own transaction. This implementation requires the local shared MySQL server and access to cms_db from Order Service. It is not suitable for separate database servers without a different coordination mechanism. A fully covered order goes directly to paid and has no provider transaction.
* Super Admin payment details now accept a partial amount and reason, account for pending and completed refunds, and use an idempotency key. The payment service already supported partial refunds. The real requests above used its local API, with approvals submitted in the browser. The new form has separate test coverage.
* Changed files include CMS migration 011 up/down and the MySQL coupon and campaign repositories. Order Service changes cover domain/checkout.go, orderevents/event.go, repository/mysql_coupon.go and mysql_order_repository.go, transport/grpc/error_mapping.go, usecase/coupon.go, create_order.go and create_order_from_cart.go and associated tests. Frontend changes cover the buyer checkout page, payment status card, admin payments API, detail panel, refund request form and refund-review tests. Chrome scripts include buyer-qa.cjs, coupon-race.cjs and role-smoke.cjs.
* The initial repository cancellation test expected the old SQL sequence. After adding the restoration step to that expectation, make test-go passed all 130 packages with tests, with 61 additional packages reporting no tests. New tests exercise global and per-user quota rejection, covered checkout and rollback.
* To repeat the race, use a disposable published QA product with stock and an active one-use QAFREE coupon covering its full price. With Playwright installed, set QA_PRODUCT and QA_COUPON and run node scripts/coupon-race.cjs in QA mode. This leaves cancelled local orders for inspection. The test covers two concurrent buyers, not a sustained load test.

### Browser and build checks

The Super Admin build and typecheck passed. The full panel run passed 107 tests. A subsequent targeted run of refund-review.test.tsx passed five tests, including three new partial refund cases. Chrome read a real disposable captured payment, disabled an excessive refund and sent ₹1.25 as 125 minor units to an intercepted submission endpoint. This browser form test did not create another refund. The two persisted refunds above were initiated through Payment Service and approved in Super Admin.

The buyer build, typecheck, lint and all 41 tests passed. The isolated scripts/checkout-mock.cjs Chrome rerun covered redirect, automatic confirmation, no-charge checkout, failure, history and cancellation. Fully discounted checkout screenshot (local artifact).

The first buyer setup received 400 editing an address. A later signup and recovery run hit the local login rate limit (429). After waiting, a fresh Chrome run saved and deleted disposable addresses with HTTP 200, logged out and received 401 on the protected profile check as expected. The address failure could not be reproduced and its cause remains unconfirmed. The race and partial refund runs used fresh buyers and skipped unrelated profile edits.

All 26 local stack containers were healthy. [User App](http://localhost:3000), [Seller](http://localhost:3001), [Analytics](http://localhost:3002), [Super Admin](http://localhost:3003) and [gateway readiness](http://localhost:8080/health/ready) returned HTTP 200. QA mode remains running. The mock's in-memory capture records are lost when it restarts. Use a fresh disposable capture for future refund tests.

## Settlement and operations follow-up · 21 December 2026

These results supersede the earlier coverage limits for coupon settlement, cancellation, fulfillment and manual order review. All amounts below are INR minor units. Tests used installed Chrome through Playwright, Mailpit, disposable local QA records and the loopback payment provider. The three orders have different purposes.

| Order | Executed workflow | Evidence |
| --- | --- | --- |
| [ord_dc9bccd97219606b507ee1510e529262](http://localhost:3003/admin/orders/ord_dc9bccd97219606b507ee1510e529262) | New disposable buyer applied a one-use seller coupon, checked out, confirmed payment and cancelled through order history | Chrome received 200 on preview, checkout and cancellation. Reload showed cancelled. MySQL joined a single 30 redemption to a 299 subtotal, 269 order total and 269 payment. Cancellation left the capture intact until a separate refund request. |
| [ord_1c166fea3aabcd6881069c2a9fe48258](http://localhost:3003/admin/orders/ord_1c166fea3aabcd6881069c2a9fe48258) | Seller packed, shipped and delivered the earlier disposable order with local tracking data | All three writes returned 200. An initial test raced the post-shipment reload. The retry resumed at shipped and MySQL confirmed delivered. |
| [ord_dddd836f3800ea0e870724c32d7a532a](http://localhost:3003/admin/orders/ord_dddd836f3800ea0e870724c32d7a532a) | Admin marked the order for review, escalated it and resolved it | Two consecutive cycles, including a retest on the rebuilt panel, returned 201 for each write. Each escalation kept the task open and each resolution closed it as approved. |

### Implementation and regression coverage

* Checkout previously dropped the coupon at the gateway and disallowed any discount in the order totals. The gateway forwards the code in internal RPC metadata. Order Service validates authoritative product prices with CMS and checks the saved discount again before initiating payment. CMS recognizes a prior redemption for the same buyer, coupon and order during retry. Gateway, CMS and Order Service were rebuilt. New tests cover mismatched totals, changed quotes, original redemption replay and limits.
* A new fixed-amount coupon was seeded directly in local CMS for seller_local_demo. The original draft was left intact. Settlement is at order level and requires a positive net payment. Usage is consumed before payment and is not reinstated on cancellation. The persisted test covered a single seller, one product and one fixed discount. Concurrent checkouts, failed-payment release, category-specific discounts, fully discounted orders and proportional partial refunds were not verified.
* Manual review returned 400 because the gateway rejected the dashboard's decision and note. The revised contract accepts those fields and the dashboard can also supply a category. The admin service now updates open tasks and records each decision. Escalation flags the task for follow-up, without external notification.
* Password-only refund approval returned 403 as required. The auth service now verifies a one-use login code against the password-authenticated account's verified email before issuing an MFA access claim. Password-only and refresh flows do not inherit that claim. Tests reject wrong accounts, channels, purposes, addresses and unverified email.
* Full backend run via make test-go passed 130 packages with tests and reported 61 without tests. Super Admin typecheck and 107 tests passed after correcting an intermediate type error for internal notes.

### Files touched in this follow-up

* api/master-api.json, docker-compose.yml and the gateway buyer order bridge and route catalog tests
* Order Service checkout domain and tests, order RPC handler, create_order.go, create_order_from_cart.go and new coupon.go and coupon_test.go under internal/usecase
* CMS coupon use case and tests, Super Admin review task repository and order payment controls
* Auth account and credential lookup, token claims and issuer, HTTP DTOs and login handler, login and token use cases and login_factor_test.go
* User checkout page, Super Admin login page, order API, review drawer and types
* scripts/mock-payment.cjs, scripts/buyer-qa.cjs, scripts/checkout-mock.cjs, scripts/role-smoke.cjs and scripts/mailpit-qa.cjs

### Refund and checkout evidence

The seller and buyer workflows used the real local APIs. For the maker step a local finance test identity submitted a refund directly to the payment service for pay_f00942bebb1aa2f48cee5b8a060b203e. This received 201 requested. The separate local demo admin used the new email code button, entered the Mailpit login code through Chrome and approved rfnd_edb08620d5bac88ec16e2a526c47b089. The API returned 200. The mock logged one refund for 269. MySQL showed succeeded, distinct requester and reviewer, one approval audit record, a refunded payment and a cancelled order. Repeating the original request with the same idempotency key returned 200 and the same succeeded refund ID.

For the rejection path the finance fixture requested 1 minor unit against the delivered order. A test assertion initially read the capitalized display name. The revised assertion checks the underlying maker ID. A rapid OTP resend returned 429. After the cooldown the admin signed in with a fresh code and rejected rfnd_3d564d54db3ac1ac848e444e8f30e2ab in Chrome (HTTP 200). MySQL showed rejected and the delivered payment remained captured for 299. Final audit counts were two each for manual review creation, escalation and resolution, one refund approval and one rejection.

A fresh Chrome buyer received USAGE_LIMIT_REACHED when attempting to reuse the settled coupon. The test removed its own cart item and logged out. The updated User App passed typecheck, lint, build and 41 tests. The rebuilt admin panel passed its production build. The checkout display change was tested separately from the persisted order. The isolated Chrome suite verified ₹2.99 minus ₹0.30, transmission of the code, redirect and automatic confirmation, failure screen, history and cancellation. Reproduce with QA_MOCK=1 QA_SCREENSHOTS=1 node scripts/checkout-mock.cjs when Playwright is available.

Checkout review screenshot from the isolated Chrome fixture (local artifact)

The local mock tracks intents and refunds in memory. Start and finish refund testing in the same mock process. MySQL preserves payment history across restarts. The admin login code must be sent to the verified demo email through Mailpit. No external payment was made. No user records, named volumes or existing local edits were removed.

At handoff 26 stack containers were healthy. The gateway readiness URL and the four roots returned 200. [User App](http://localhost:3000), [Seller Dashboard](http://localhost:3001), [Session Analytics](http://localhost:3002) and [Super Admin](http://localhost:3003) remain in local QA mode.

## Follow-up on 21 December 2026

The local order workflow persisted successfully. The initial report below is historical. Its payment blocker and container snapshot applied before the follow-up.

| Check | Evidence |
| --- | --- |
| Seller | Product QA1797848524240 was published in the earlier run. The seller opened the paid order in Chrome. |
| Buyer | New disposable buyer verified by Mailpit. Profile save, address creation and editing, notification preference update, search, stock filter, price sort, wishlist, cart and checkout succeeded. The order appeared in history. |
| Payment | The local fixture returned a Stripe-like intent. The signed capture webhook received HTTP 200. MySQL joined order_db.orders and payment_db.payments by the same order ID, showing paid and captured. |
| Analytics | Chrome opened Journey Explorer for the session recorded in MongoDB. It displayed the exact order detail path. This establishes a page view, not a separate payment event. |
| Super Admin | The paid order was present in Orders and its detail page opened. An early assertion read the loading state. Waiting for the order identifier fixed the test. |

The first persisted order is [ord_dddd836f3800ea0e870724c32d7a532a](http://localhost:3003/admin/orders/ord_dddd836f3800ea0e870724c32d7a532a). This link requires a local admin login. No real card or payment service was used.

### Timeouts

Local gateway budgets changed from two to eight seconds for user and search calls and from three to twenty seconds for buyer order RPCs. Local Typesense and product lookup timeouts increased from 300 ms to two seconds. Autocomplete search and cache limits changed from 150 and 50 ms to 1200 and 250 ms. Production defaults are unchanged.

The first bounded run used three requests at a time against the local gateway. Search returned 30/30 HTTP 200 responses with p95 336 ms and maximum 593 ms. Autocomplete returned 30/30 with p95 and maximum 34 ms. No profile timeout occurred during the first persisted run. This is a local regression sample. The 7.1 GiB host still approached full memory and swap during builds. These checks do not establish performance under arbitrary saturation.

### Running the local fixture

Use `python3 scripts/mode.py qa` to run all four applications with compose.qa.yml. The additional Node service shares only the payment container's network namespace and listens on loopback. Each launch supplies a fresh webhook key. The fixture auto-captures new local intents, keeps its idempotency map in memory and sends events to the local payment service. Order and payment rows remain in MySQL. Normal user mode does not enable the mock. Switch to it with `python3 scripts/mode.py user` when finished.

The new scripts are scripts/mock-payment.cjs and scripts/check-local-latency.cjs. The existing buyer and role checks now accept QA_PERSIST=1 with QA_PRODUCT for a new disposable checkout and QA_ORDER for seller and admin verification. The test creates persistent local records. QA_EXPORT=1 exercises analytics CSV download. Only supply the path and matching disposable session to the journey check. Do not save credentials or session identifiers in reports.

### Regression checks and fixes

* Docker Desktop restarted with existing volumes. The first order still joined to a captured payment after restart. The QA launcher plan was checked and the stack was brought up with its Compose files and targeted rebuilds.
* The seller campaign calendar returned 400 because the request schema omitted the month. The revised schema and gateway route tests cover that parameter. The team page returned 404 because the read route was missing. The gateway and CMS now return a paginated list restricted to the authorized seller. Chrome found the seeded owner, rejected an empty invitation form and reopened the paid order.
* Analytics export returned 400 because the runtime lacked timezone data. The rebuilt session service embeds it. Chrome downloaded a nonempty CSV. Admin order detail and settings tab checks passed.
* Cart preview returned 503 because CMS rejected the requested_at field. CMS now accepts the field and evaluates eligibility using server time. CMS tests including the new request case passed and the container was rebuilt.
* One address edit returned 504 despite saving the change. A matching request ID showed the service finished successfully in 1,735 ms. MySQL confirmed the edited street. The gateway interceptor still imposed 700 ms on user calls, 300 ms on search and 1,500 ms on orders. Local client deadlines now match the longer handler budgets. Gateway tests passed including local and production deadline checks. A Chrome assertion also raced the stock filter update. The test now waits for the checked state.
* The full Go run passed 130 packages with tests. Another 61 had no tests. The later CMS and gateway changes received targeted Go runs. After the checkout polling change, 41 User App tests, typecheck, lint, image build and the isolated Chrome checkout suite passed. The four original frontend suites and builds are listed below.

### Final verification

The draft coupon preview returned HTTP 200 with valid false and COUPON_NOT_ACTIVE. An earlier assertion expected lowercase. The revised Chrome test checks the API decision and visible reason. Checkout then exposed HTTP 400 because the gateway rejects the UI label mock. The local QA build sends the accepted stripe identifier and the payment service uses its loopback Stripe-like fixture. No external provider was contacted.

Chrome created [ord_1c166fea3aabcd6881069c2a9fe48258](http://localhost:3003/admin/orders/ord_1c166fea3aabcd6881069c2a9fe48258), confirmed automatically and found the paid order in history. Capture returned 200. MySQL confirmed paid and captured for both orders. Seller and admin opened the second paid order. The analytics path check applies to the first order. After restricting automatic confirmation to the expected provider, the final image passed the isolated QA_MOCK=1 checkout test for redirect, automatic confirmation, failure, history and cancellation. No third persisted order was created.

The rebuilt gateway served 30/30 search requests (p95 93 ms, maximum 331 ms) and 30/30 autocomplete requests (p95 and maximum 28 ms). Chrome saved the address edit with HTTP 200. User App lint, typecheck, 41 tests and Docker build passed. All four application roots returned HTTP 200. At handoff 26 containers were healthy, 10 initialization and migration jobs had exited with code zero, and User App and gateway readiness returned 200. QA mode remains running with automatic local capture enabled.

### Follow-up files

* compose.qa.yml, compose.modes.yml, scripts/mode.py, scripts/mock-payment.cjs, scripts/check-local-latency.cjs and the buyer, checkout-mock and role Chrome scripts
* frontend/user-app/Dockerfile and the checkout feature's payment-step.tsx and checkout-page.tsx
* api/master-api.json and gateway internal files clients/service.go, clients/timeouts_test.go, handlers/search_handler.go, transport/http/routes.go and usecase/route_catalog_test.go
* backend/services/session-service/Dockerfile and CMS cmd/server/main.go, internal/domain/seller_staff.go, internal/repository/mysql_seller_staff_repository.go and internal/transport/http/{coupon_test,dto,handler,team_test}.go

### Remaining coverage limits

A draft coupon can exercise rejection only. Checkout does not forward or redeem a coupon and the order domain requires zero discounts. Valid discount settlement remains unsupported. Cancellation was tested with isolated responses only. Live fulfillment, refunds, invitation delivery, retention changes and admin writes were not exercised. No recommendation widget was mounted. The route checks do not establish exhaustive coverage of every control. The Chrome extension was unavailable, so Playwright drove installed Google Chrome.

## Initial run

This run used the dev checkout, Docker Desktop (desktop-linux), Compose and Playwright with installed Google Chrome in an isolated profile. The Chrome extension was unavailable. Checks used local demo roles, disposable buyer identities, local Mailpit and a disposable seller listing. Existing cms-schema.sql and named volumes were preserved. No deployment, push or real payment was performed.

## Frontend checks

| Application | Unit tests passed | Test files | Typecheck | Production build |
| --- | ---: | ---: | --- | --- |
| [User](http://localhost:3000) | 41 | 22 | Passed | Passed |
| [Seller](http://localhost:3001) | 87 | 33 | Passed | Passed |
| [Analytics](http://localhost:3002) | 86 | 25 | Passed | Passed after range change |
| [Super Admin](http://localhost:3003) | 107 | 42 | Passed | Passed |

User ESLint passed. The first unrestricted Vitest run had seller timeouts under memory pressure. The rerun used one worker and a 15-second test timeout. The initial analytics suite had 85 tests. The extra test verifies the funnel request duration.

## Chrome evidence and limits

* User public routes rendered at 1366×844 and 390×844. Home, categories, deals, search, signup, login and recovery passed the repeated smoke run, including required-email feedback on all three forms. An initial search 504 and console error did not recur on that run. The public checks detect blank content, horizontal overflow and request errors. They do not validate every visual detail.
* Verified signup, Mailpit verification, password reset with a second OTP, login, profile save, address creation, orders and notification preference page access, empty wishlist and cart, and the empty checkout guard. Repeated authentication eventually returned HTTP 429. No rate limits were disabled.
* Seller login and navigation reached overview, products, orders, offers, analytics, team, audit and product creation. Saved a draft and clicked Publish for QA1797848524240. The initial status assertion timed out due to letter case. Buyer search, detail and wishlist requests succeeded for the listing.
* Session Analytics login and navigation reached overview, live, journey, funnels, heatmaps, cohorts, reports and privacy. The first login test used a truncated demo identifier. Correcting the test resolved the 401. The funnel endpoint returned 409 AGGREGATE_NOT_READY twice. Its initial seven-day query exceeded the configured 24-hour raw fallback when aggregates were missing. The funnel page now defaults to Today and retains longer selectable ranges.
* Super Admin login and navigation reached overview, users, sellers, orders, payments, refunds, sessions, search, settings and audit. The audit list returned 400 twice. The gateway rejected query fields absent from AuditLogListRequest. Added from, to, action and request_id to match the service and UI and extended the route catalog regression test.

## Reproduction

Run scripts/user-smoke.cjs, scripts/buyer-qa.cjs and scripts/role-smoke.cjs with Node and Playwright available on NODE_PATH. Use QA_DIR for a pre-existing screenshot directory, QA_PRODUCT for the exact published test title and a positional role of seller, analytics or admin for the role script. The optional seller --publish flag creates a disposable listing. Buyer QA creates a disposable local account each run. Use the corresponding local services and allow login rate limits to reset between runs.

## Regression results

* The rebuilt analytics container passed the eight-route Chrome smoke run. The default funnel now loads without HTTP 409. Longer ranges still depend on aggregates.
* The rebuilt gateway passed the 11-route admin Chrome smoke run, including the previously failing audit log. The gateway usecase package passed with the extended schema check.
* make test-go completed with exit code 0 using GOMAXPROCS=2 and GOFLAGS=-p=1. Go reported 130 passing packages and 61 packages with no test files. The first attempt could not write the sandboxed build cache. An unrestricted concurrent attempt was interrupted under resource pressure.
* Browser checks used Playwright's Chrome channel. Desktop and mobile checks are browser viewport tests. The authenticated flows were desktop only. No device hardware was used.

## Shopping and session results

The final shopping run used the documented buyer demo login after confirming the cart and wishlist were empty. Chrome searched for QA1797848524240, selected ascending price and in-stock filtering, opened the product, added and removed the wishlist entry, added the item to the cart, increased quantity from 1 to 2 and back, checked empty coupon validation, reached Create payment, then removed only the test item. These checks verify filter interaction with a single matching result. They do not prove ordering across multiple products or valid coupon redemption.

Logout originally produced HTTP 401 even though local state cleared. The frontend sent a bearer token with an empty body, while the service only accepted a refresh token. The service now verifies the bearer and checks the session owner for current-session logout. All-device logout still requires a refresh token. This avoids storing refresh credentials in browser storage. The regression test checks invalid credentials, all-device denial and isolation between two sessions. The full Go suite passed again. After recreating Auth, protected requests returned 401 until the gateway restarted. The final shopping run received HTTP 200 on logout and a subsequent protected visit redirected to login. Issued access tokens retain their existing expiry behavior.

The isolated scripts/checkout-mock.cjs Chrome test passed checkout request checks, payment confirmation, failure screen, order history, detail and cancellation using intercepted responses. No real provider was enabled. The local payment service had empty allowed and default provider settings. There is no persisted paid QA order for seller or admin verification. The mock test cannot establish payment settlement, inventory changes, fulfillment, refunds or backend order cancellation.

MongoDB recorded three page_view events for the unique product path. During heavy load, search and autocomplete intermittently returned 503 or 504. One repeat profile update also returned 504. Service logs contained timeouts and the host approached its RAM and swap limits. The exact cause remains unresolved. A successful later shopping run and public smoke run do not rule out recurrence.

Desktop storefront (local artifact) and mobile storefront (local artifact) are among 14 public screenshots in the screenshots directory. Private account screens were excluded.

## Files

* Root AGENTS.md and docs/qa/local-verification.md with screenshots
* scripts/user-smoke.cjs, scripts/buyer-qa.cjs, scripts/role-smoke.cjs and scripts/checkout-mock.cjs
* api/master-api.json and backend/services/api-gateway/internal/usecase/route_catalog_test.go
* backend/services/auth-service/internal/repository/mysql_token_repository.go, transport/http/handler.go, usecase/token.go and usecase/token_security_test.go under that internal directory
* frontend/session-analytics-dashboard/src/features/funnels/pages/funnel-analysis-page.tsx and its test
* backend/go.work.sum gained two dependency checksums during Go testing

## Initial run state and gaps

Seller Dashboard showed the listing as published. Session Analytics Journey Explorer displayed its exact path for a recorded session in Chrome. The seller listing and disposable accounts remain local. No existing cart or wishlist items were removed.

At the final check all 21 running Ecommerce containers were healthy. The two database initialization and eight migration containers exited successfully. User App health and gateway readiness both returned HTTP 200. The other three dashboards and Super Admin service were stopped after testing. An earlier RabbitMQ restart temporarily interrupted User Service startup. The project launcher completed on retry without volume deletion.

Coverage remains partial. The route checks do not cover every button, every validation branch, all responsive breakpoints or every error and loading state. Gaps include address edits and deletion, preference changes, recommendation display (a query hook exists but no mounted storefront consumer was found), real coupon discounts, seller offers and team changes, analytics export and privacy mutations, admin changes and the persisted cross-role order workflow. No external provider was contacted. The reported results are unsuitable as full release sign-off.

For the focused buyer shopping test set QA_SHOPPING_ONLY=1 and QA_PRODUCT to the disposable listing title. It uses the buyer demo account and expects an empty cart and wishlist. The role script accepts QA_ROUTE to check a single route. The mock checkout script uses only local Chrome and the running User App.
