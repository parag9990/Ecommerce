# Run one workflow at a time

Start Docker Desktop and use Python 3.9 or later with Docker Compose v2.24.4 or later. From the repository root run `python scripts/mode.py seller`. On Windows you can also use `py -3 scripts/mode.py seller`.

| Mode | Address | Use |
| --- | --- | --- |
| seller | http://localhost:3001 | Seller dashboard only. Sign in, manage the catalog, team, coupons, campaigns and order fulfillment. Publish products with image URLs. Search runs while products are published so it can index them. |
| user | http://localhost:3000 | Full customer app including search, cart, wishlist, orders, payment and visit tracking. Provider-backed payments need sandbox configuration. |
| catalog | http://localhost:3001 | Smaller seller stack for publishing and indexing products. Order fulfillment requires seller mode. |
| buyer | http://localhost:3000 | Browse published products, search and record buyer page visits. Use user mode for the full shopping flow. |
| cms | http://localhost:3001 | Use the seller CMS for coupons, campaigns and product moderation. |
| analytics | http://localhost:3002 | Sign in as an analytics admin and inspect the previously recorded buyer visits. |
| checkout | http://localhost:3000 | Use cart, wishlist, recommendations, orders and payment. Provider-backed payments require sandbox configuration. |
| admin | http://localhost:3003 | Use the superadmin dashboard and its dependencies. |

1. Run `python scripts/mode.py seller`, create a product, publish it and note its title or ID.
2. Run `python scripts/mode.py user`. Find the product and open its detail page.
3. Run `python scripts/mode.py analytics`. Open the sessions page. Choose **All statuses** for older sessions, select the time range, and use **Next** to see later pages. A private browser window creates a separate buyer identity. Navigation within one visit belongs to the same session.
4. Run `python scripts/mode.py admin` and check the order in the superadmin panel after placing it in user mode.
5. Run `python scripts/mode.py stop` to stop the project. Shared MongoDB, MySQL, Typesense and broker volumes persist between modes. Keep the same Compose project name. The Compose option `down -v` erases volumes.

Add `--plan` to any mode command to list its dependencies without starting containers. The launcher stops only services in this project outside the selected mode. It keeps shared services running, builds changed images, starts migrations and waits for configured health checks. On failure inspect `docker compose ps -a` and `docker compose logs --tail 80 SERVICE`. Login instructions are in the [local access guide](../LOCAL_ACCESS_GUIDE.md).

For a low-memory laptop, the launcher defaults Compose parallelism to one. Check actual usage with `docker stats --no-stream` after switching. The full user and admin roles still need the order and payment stack. Use the same checkout directory and Compose project name for every switch. A product's saved image URL must still point to a reachable image.

To extend a role, define the new service and its required dependencies in Compose, wire its gateway route or gRPC client, then add the service name to the relevant list in `scripts/mode.py`. Check the role with `--plan`, start it and exercise the new route from its frontend.
