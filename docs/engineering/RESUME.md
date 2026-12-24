# Ecommerce checkpoint

Read [the workflow](MASTER_WORKFLOW.md) first. Maintain this file as the backlog, acceptance matrix, decision log, run history and release checklist. Append run results and update affected rows together. Earlier [local observations](../qa/local-verification.md) need fresh verification.

## Candidate and decisions

- START-23, 2026-12-23 IST. Local dev and origin/dev at 227ec298e44f6ce6cff72b86a4c26533b4addb8a. The tested code includes 106 pre-existing status entries including untracked scripts and migrations. See ignored .qa-local/start-state.txt. A clean dev checkout cannot reproduce these results. Delivery branch codex/engineering-workflow is for instructions and records only.
- GitHub returned no open issues or CI runs for the base SHA. Inspect [PR 2](https://github.com/parag9990/Ecommerce/pull/2) before touching readiness. Its concurrent probe change is outside this candidate.
- D01 Preserve ecomqa23 volumes. Use .qa-local/runtime with ecomqa23-network and loopback ports. Verify the rendered project name, bind paths and network before each launch. Refresh the local copy after changes, retaining isolation. Never run the default project for these tests.
- D02 Keep the tracker URL in ignored .qa-local/tracker.url. Sync pending until an authorized sheet session can read headers and verify writes. No personal browser profile.
- D03 Defer load generation until T03 passes and host memory recovers. Initial host RAM 7.1 GiB, swap nearly full. External payment providers excluded.

## Acceptance matrix and ordered backlog

| ID | Priority and owner | Required evidence | State and dependency |
|---|---|---|---|
| T01 | P1 Infra | Isolated user mode, migrations exit zero, live and ready 200 | Passed. QA-01 Docker Desktop rejected temporary directory MySQL bind. Project-local copy verified |
| T02 | P1 User | Chrome home, search, categories, deals, signup, login, recovery, validation, Mailpit OTP, addresses, history and session | Smoke and account checks passed. Session correlation pending |
| T03 | P0 Commerce | Seller publish, buyer discovery, cart, wishlist, coupon and one mock capture matching total, seller order, stock, notification, analytics and admin records | Await T02 and isolated QA mode |
| T04 | P0 Order and payment | Replay, last unit, cancellation, refund, reconciliation and fault recovery agree across ledgers | Await T03 |
| T05 | P1 Role dashboards | Seller team, audit, offers, fulfilment. Analytics funnels, privacy and retention. Admin users, moderation, payments and audit | Await T03 |
| T06 | P1 QA | Workflow section 5 counts, five screen sizes, accessibility and cross-session persistence | Await T03. Count by method and unique ID |
| T07 | P1 Platform | Go, vet, race, frontend locked install, tests, build, lint, types, Buf, CI go/frontend/proto/containers | Partial |
| T08 | P1 Infra | All launcher modes, clean install, upgrade, restart, schema history, indexed queries, workers, event delivery and local manifests | Pending. CMS 008 and 010 present, 009 absent, verify history |
| T09 | P2 Performance | Matched load, percentiles and resource traces | Deferred per D03 |

## Inventory scope

Compose defines gateway, auth, user, product, search, recommendation, wishlist, cart, CMS, order, payment, notification, session and superadmin services. T02–T05 cover their user-facing boundaries. T08 covers MySQL, MongoDB, Redis, RabbitMQ, Kafka, Typesense, Mailpit, cart expiry, session retention and payment reconciliation. Jaeger, OpenTelemetry and Prometheus support T09. Detailed route, event and optional feature classification remains open.

## Release gates

Release blocked until T01–T08 pass on one candidate, all critical defects are closed, browser errors explained and CI verified. No external sandbox, integration, deployment or production readiness claimed.

## Session log

- 13:09–13:13 IST T01. From .qa-local/runtime run `python3 scripts/mode.py user`. Docker Desktop desktop-linux Compose 5.5.1. Nine jobs exited 0. User 3000 and gateway 8080 /health/live and /health/ready returned 200. See startup.log under .qa-local.
- T07 `GOMAXPROCS=2 GOFLAGS=-p=1 make test-go` exited 0, 130 cached package results, 61 packages without tests. No fresh execution claimed. See go.log. Corepack could not load pnpm 11.5.0 via its wrapper.
- 13:13–13:14 IST T02. With Playwright on NODE_PATH run `QA_DIR=.qa-local/screens node scripts/user-smoke.cjs`. Headless Google Chrome 159 passed 14 page renders at 1366×844 and 390×844, six required-email checks and the console/network/overflow assertions. See smoke.log and screens. Browser connector timed out. Headed verification pending.
- 13:14–13:15 IST T02. `node scripts/buyer-qa.cjs` exited 0. Mailpit signup, verification, recovery, login, profile, address create/edit/delete, notifications and logout. Protected route redirected after logout with expected 401. See buyer.log. One UI signup, two address creates including one deleted. No bulk dataset, purchase or payment. Database counts unverified.

## Next action

Run `free -h` and `docker compose -p ecomqa23 ps -a` in .qa-local/runtime. The host reached 253 MiB available with full 4 GiB swap during one Chrome session. Keep user running. Once memory pressure clears, validate mock settings and run `python3 scripts/mode.py qa` there on this local candidate, then seller on 3001, analytics on 3002 and admin on 3003. Use the local scripts/role-smoke.cjs with the role argument and correlate T03 before scaling. Check branch delivery, CI and tracker sync. Never publish the pre-existing application changes as part of this documentation branch.
## Linux v3 · 23 Dec 2026 15:03 IST

Dirty dev 227ec29 matches remote dev at entry. See ignored v3-start.txt. Existing ecomqa23 stopped, preserve QA2026122301. Resume T03 after staged resource checks. Historical instructions to start all QA services are superseded.

### V3-01 · local catalog recovery, 15:02–15:12 IST

- Linux host 7309 MiB RAM, 4095 MiB swap, 143 GiB free on project disk. Docker Desktop VM 5.78 GiB limit, 179 GiB free inside. All QA containers initially stopped. No recorded container OOM. Nine init/migration containers previously exited successfully, no migrations rerun. Retain existing ecomqa23 data. One published synthetic shirt, 5 units at INR 799, zero reservations and only published outbox statuses before preview. No new accounts, orders or listings. Historical T02 signup lacks fresh-login proof.
- Recovery profile only. From the existing checkout with Docker Desktop running, execute `python3 scripts/laptop.py doctor`, then `python3 scripts/laptop.py plan`, `python3 scripts/laptop.py start` and `python3 scripts/laptop.py health`. Open http://localhost:3000 without login. Stop with `python3 scripts/laptop.py stop`. Requires the original ignored QA runtime, indigo.svg, existing DB container, Docker network, source containers and cached images. No fresh installation claim. The ownership file records exact IDs. Do not run a second stack on these ports.
- Uses the existing static User App and product binary via a loopback GET-only proxy on 8080. Port 3001 serves the fixture image only. No seller dashboard, gateway, login, search, events pipeline, shopping, payment or reporting acceptance. Gateway readiness returns 503 by design in preview. The separate reader has no publishing worker. Never use it as a writer. The regular services and their outbox configuration remain unchanged. Scope limited to this idle synthetic dataset.
- V3-01a recovered from Docker index vs platform image ID mismatch by comparing manifest digests. V3-01b stale bind length after Nginx edit resolved by remount on restart, nginx -t passed. V3-01c missing swap metric incorrectly allowed startup, regression now passes. Six tests via `python3 scripts/test_laptop.py`. POST rejected with 405. Warm start 7.512 s and 8.043 s with MongoDB up, 16.245 s including MongoDB restart via clean shell. No rebuild. Three containers with zero automatic restarts and OOM flags false. Google Chrome 159 headless via `NODE_PATH=.qa-local/chrome23/node_modules node scripts/catalog-smoke.cjs` passed 1366 and 390 px price, image, overflow and reload checks after restart. See ignored v3-browser.log and catalog-{1366,390}.png. Self-review only.
- Host available 2434 MiB before MongoDB and 1806 MiB after first start. Swap used rose from under 1 MiB at entry to 641 MiB after Chrome. Memory pressure recovered, I/O stalls remained elevated, kernel reported repeated USB resets. No host tuning. Preview reserves 1024 MiB and checks 800 MiB extra for MongoDB or 192 for each small container. Chrome allowance 600 MiB. These are provisional budgets. No full-stack performance comparison or 15-minute stability pass.
- GitHub PRs 2–4 open at entry. PR 4 run 51286540366 failed. CI-03, CI-04 and CI-06 remain open. Tracker queued locally. Do not merge. QA and persistent demo remain separate. Plans only for user, cms, admin, analytics and qa in .qa-local/runtime. Legacy launch rebuilds and can stop other roles.
- **Resume here** with `python3 scripts/laptop.py doctor` and `python3 scripts/laptop.py health`. T03 remains open. Establish sufficient headroom for MySQL, RabbitMQ, Redis, Kafka, gateway, auth and Chrome before moving off the preview. Check runtime drift and mock isolation. Stop preview before role startup. Reuse the saved product for seller verification and the first buyer journey. Then continue the 12-account UI milestone. Never republish the existing SKU. Full daily shop, stability, role switches and fresh install remain blocked or untested.

### V3-03 · 2026-12-23 IST

On the dirty local dev candidate, recovered the isolated preview after transient pressure holds. Added a bounded recovery check and swap activity guard. Nine controller tests passed. The isolated account stack verified one synthetic customer via Google Chrome UI registration, Mailpit OTP, login, logout and a second login with a fresh context. Both user and credential counts increased by one. An initial missing cart dependency yielded 502. Starting cart and replaying login produced four 200 cart reads, including reload. This evidence applies to the local staged run only. Full account launcher acceptance is pending. Stopped the account stack and restored the preview. Available RAM fell to 1219 MiB. Resume T03 after capacity recovers. No order or additional listing. Do not scale until the seller-to-buyer journey passes.

## Linux recovery · 2026-12-24 16:51 IST

- Dirty dev 227ec29 matched fetched origin/dev. Preserved 110 incoming status entries. Delivery on PR 3 from dc5a6b2 includes the owner workflow, daily Make targets and guide. Other local changes including account-mode tooling remain outside this delivery. GitHub Issues and repository records supersede external tracking.
- T01 partial. Initial catalog unavailable with no active containers. Reused ecomqa23 MongoDB, reader and static preview. No rebuild or migration. Chrome 159 headless rendered SKU QA2026122301, INR 799 and image at 1366 and 390 after reload. Product GET 200. Evidence under ignored .qa-local/catalog24.log and catalog-{1366,390}.png. Cached preview does not establish source parity or full gateway readiness.
- T07 controller 13/13 locally and 9/9 on delivery. Warm make doctor plan run health, storage-report and cleanup-preview executed. No stop or full stack test. Initial 3520 MiB available, 512 MiB swap used. Post-check 1917 MiB available, 1053 MiB swap used, 143 GiB free disk. Docker VM 5.78 GiB. Three containers with zero restarts and OOM flags false. Build cache 11.55 GB. No cleanup.
- Next run make doctor and make health. Keep preview available until safe transition. Reproduce QA-04 notification shutdown on isolated dependencies, then resume T03 seller-to-buyer with simulator before expanding T02 beyond the one previous account. No new registrations, payments or stability acceptance in this run. Release blocked.
