# Ecommerce local development and QA

The Linux resource-aware edition in [MASTER_WORKFLOW.md](docs/engineering/MASTER_WORKFLOW.md) supersedes earlier startup, QA order and scheduling defaults below. UPGRADE & RESUME and RESUME check resources and recover the existing storefront before scaling. RUN starts only the verified daily profile. DEMO uses synthetic seller and buyer records. PAUSE checkpoints owned jobs. STOP stops owned workloads only. Preserve the previous scope limits for read-only commands.

Reference branch is dev in parag9990/Ecommerce. Inspect the actual checkout, branch, status, structure, docs and Compose configuration first. Preserve all local work including untracked files. Never discard changes, delete existing volumes or user data, expose secrets or make real payments. Use only local development and test environments, disposable data and local demo accounts. Never push or deploy without explicit approval.

Execute routine development, dependency checks, troubleshooting and tests yourself. Inspect errors and logs, fix bugs and retest until requested coverage is complete or a genuine blocker requires the user. For each bug reproduce it, identify the cause, fix it, add regression coverage where appropriate, rebuild affected containers, retest in Chrome and verify related flows.

Read scripts/mode.py, packages documentation, Makefile, docker-compose.yml and compose.modes.yml. Check Docker Desktop connectivity and context, migrations, container health, logs, gateway readiness and frontend access. Use python3 scripts/mode.py MODE to start and rebuild automatically. Switching modes stops other roles. Verify ports from configuration.

For full QA proceed in order, starting with User App alone. Discover additional features from routes and source and test all implemented functionality of each application.
1. User App (user, localhost:3000). Cover registration, local OTP, login/logout, test recovery, profile and addresses, home, categories, listings, details, search, filters, sort, wishlist, cart add/update/remove, coupons where available, checkout, mock/sandbox payment, placement, history, cancellation, recommendations and session tracking.
2. Seller Dashboard (seller, localhost:3001).
3. Session Analytics (analytics, localhost:3002).
4. Super Admin (admin, localhost:3003).

Use @Chrome for real frontend interaction and reusable Playwright tests against local Google Chrome where appropriate. Check navigation, buttons, forms, validation, loading and error states, API responses, console and network failures, desktop and mobile layouts. Finally publish a disposable seller product, find and order it as a buyer, verify the seller order, analytics activity and admin records.

Run applicable automated tests, frontend checks, builds and backend tests. Report executions, passes, failures, bugs and fixes, changed files, remaining issues, Docker status, URLs, screenshots where supported and blocked or untested coverage. Never claim a pass without execution. Leave User App and required services running for manual verification.

## Persistent Ecommerce commands

Read [the full workflow](docs/engineering/MASTER_WORKFLOW.md) and [the current checkpoint](docs/engineering/RESUME.md) before executing an Ecommerce command. Reconcile HEAD, local edits, remote dev, PRs, CI and dataset state before trusting previous evidence.

- START ECOMMERCE initializes or reuses records and runs baseline checks. RESUME ECOMMERCE continues the highest priority unfinished task. FIX ECOMMERCE reproduces and repairs defects.
- TEST ECOMMERCE runs isolated regression without source changes. VERIFY ECOMMERCE reruns acceptance without fixes. RELEASE CHECK ECOMMERCE evaluates gates without deploying.
- REVIEW ECOMMERCE and STATUS ECOMMERCE are read-only. SAVE & CLOSE ECOMMERCE checkpoints and stops work while preserving data and services.
- Use the workflow's authorization limits. Only publish explicitly authorized, reviewed changes on focused branches targeting dev. Never push directly to dev or main. Keep synthetic QA isolated, including networks and volumes.
- Update the checkpoint and linked evidence after milestones. Keep raw logs, browser artifacts and test manifests under ignored .qa-local/. Use concise Hinglish updates and English project records.

Use only the local repository and GitHub for project records. SYNC ECOMMERCE reconciles local work and GitHub, publishes reviewed eligible commits on focused branches and verifies remote SHAs. Follow section 21 of the owner workflow for merge gates. SAVE & CLOSE also publishes eligible work.
