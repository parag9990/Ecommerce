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
