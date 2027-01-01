# Frifim interface prototype

From the repository root, run (requires Python 3):

```sh
make mockups
```

The static server binds to all network interfaces on port 8765. It runs independently of `make dev` (port 8080 by default) and `make docs` (port 8766 by default), so all three can be served at the same time. Choose another port with `make mockups MOCKUP_PORT=8767` and stop the server with Ctrl+C.

Open `http://localhost:8765/` or the laptop's LAN address on port 8765 for the public entry, login and signup flows. The signed-in interface is also directly available at `/app.html#home`, `/app.html#finance` and `/app.html#shopping` for design review. The previous hash links on `/` redirect to the appropriate app screen. An invitation can be previewed at `/?invite=example`.

The prototype is a standalone HTML/CSS/JavaScript sample with fictional data, local interface interactions and native dialogs. Login and signup simulate authentication without sending or storing credentials. Signup demonstrates the adult-only beta's client-side date-of-birth check and discards the date after validation. Creation forms simulate submission. Demo item states reset on reload. Theme, language, the most recently selected example household, and its default currency are stored in the browser. Monthly budget totals use illustrative exchange rates. The application backend and database are independent of this prototype.

See the [product and interface design brief](../docs/product-design.md) for the agreed workflows, palette, and open design questions.

See [signup and account planning](signup-notes.md) for the initial account data proposal and privacy research for future deployment.
