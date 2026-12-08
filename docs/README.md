# Ecommerce

Scalable backend development for a high-performance e-commerce website platform.

This is the development branch.

## Local Runbook

The canonical local setup documentation starts here:

- [Local Runbook Index](LOCAL_RUNBOOK_INDEX.md)
- [Full Local Runbook](runbook/05_FULL_LOCAL_RUNBOOK.md)
- [Runbook Folder README](runbook/README.md)

Use the root [docker-compose.yml](../docker-compose.yml) as the local runtime source of truth. The local access guide includes seeded seller, session analytics admin, and superadmin demo credentials; the buyer records are seeded by Auth and User migrations. Provider-backed payments require a configured sandbox.

For a smaller local stack, see [Run one workflow at a time](runbook/11_LOCAL_MODES.md).
