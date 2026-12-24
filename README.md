# 🛍️ Ecommerce

**[अपना पैकेज चुनें और चलाएँ →](packages/README.md)**

🏪 Seller Dashboard · 🛒 User App · 📊 Session Analytics · 🛡️ Super Admin

[Developer documentation](docs/README.md)

### Linux warm catalog

From the repository root with Docker Desktop running, use `make doctor`, then
`make plan`, `make run` and `make health`. Open [the storefront](http://localhost:3000).
This read-only preview requires the existing local ecomqa23 containers, dataset,
image and ignored runtime files. It cannot initialize a fresh clone. Login,
search, cart and payment require separate services. Use `make stop` to stop
preview containers owned by the launcher. Use `make cleanup-preview` to list
browser artifacts without deleting them. See the [checkpoint](docs/engineering/RESUME.md).
