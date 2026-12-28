# T03 · Seller-to-buyer acceptance, 24 December 2026

## Result

The paid path passed against the isolated ecomqa23 installation. The payment
provider was a local simulator. No card, external provider or real funds were used.
The result applies to the running QA images and local buyer build, not a fresh
build of dev or any single PR.

| Check | Observed result |
| --- | --- |
| Data preservation | Reused seller publication and previously verified synthetic customer. No duplicate product or registration. |
| Schema | Order version 7 and payment version 6, both clean. Zero orders and payments before checkout. |
| Seller | Chrome login HTTP 200. The product table showed QA2026122301 as published. |
| Buyer | Separate Chrome session. Saved a synthetic delivery address, HTTP 201. Opened the existing product detail, added one unit and reviewed the cart. |
| Amount | One unit at INR 799.00. No coupon. Discount zero. Expected 79900 minor units. |
| Checkout | One submission returned HTTP 200 and pending_payment. The loopback callback returned 200. The buyer reached the paid confirmation page. |
| Persistence | Fresh login, order detail and reload showed paid. Seller order list showed paid and its detail opened. |
| Database | One paid order joined to one captured INR payment, captured_amount 79900, attempt 1. One succeeded intent in the local SQLite ledger. |
| Inventory | Previously recorded stock 5. Product API returned stock and available quantity 4 after purchase. |
| Events | OrderCreated and OrderPaid automatically published at 12:37:47 and 12:37:50 UTC after broker recovery and creation of the missing order.events topic. |

Order ID `ord_729252ead5ef03f4ad9b568e0b7a258d` belongs to the synthetic dataset.
The product detail path is `/products/prod_3f18f5190e8d23c0da986e94`.
Do not resubmit checkout when rechecking this order.

## Follow-up checks

- Search, coupon redemption, shipment, notification consumption, analytics attribution and provider sandbox processing remain unverified here.
- The first product view received wishlist HTTP 502. Adding the scoped wishlist service restored HTTP 200 with Kafka event features disabled. Exercise full event processing separately.
- Provision the configured Kafka topic before enabling order publishing. Verify both outbox records reach published before stopping the broker.
- The initial simulator needed forced shutdown after the ledger was confirmed complete. The replacement passed the isolated restart and refund test and exited cleanly as PID 1. Recheck this version with the full checkout on the next integrated build.
- The ignored local evidence includes seller24.log, buy24-pre.log, paid24.log, seller-order24.log and persist24.log. Keep credentials and browser state local.

## RESUME-24F · publication verified, downstream delivery blocked

Read back the same synthetic order after restart. Both OrderCreated and OrderPaid
had status published, a publication timestamp and seven attempts. Kafka
order.events partition 0 had end offset 2. A direct partition read with auto
commit disabled matched both event types and the original order ID. Neither
payload contained email. No new payment or order was submitted.

The order publisher writes Kafka. The notification consumer binds RabbitMQ
topic exchange order.events using event type keys. No matching bridge was found.
A temporary Go overlay test (.qa-local/contract24_test.go) reproduced the failure
with a synthetic OrderPaid message. DecodeEnvelope rejected aggregate fields.
After removing those, BuildTrigger rejected payment details. Mapping only the
common fields failed recipient validation. A notification-shaped positive control
with synthetic name and email passed. Keep strict decoding. A consumer needs a
trusted recipient lookup and explicit event mapping with replay protection.
This probe did not send email. Notification consumption and analytics attribution
remain open before dataset expansion.

The local simulator regression on the integrated PR 8 tree passed intent replay,
capture, restart and refund limits in an isolated network-disabled container.
