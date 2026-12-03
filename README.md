# Mancala on Laravel for Go

Laravel serves the Vue application, issues signed WebSocket tickets, and processes lobby updates from the queue. Each game has a Go guest and an independent SQLite database in a Cloudflare Durable Object. A second Go guest tracks the public lobby. The source viewer loads the board, game and directory directly from the guest files compiled by TinyGo.

## Run locally

Install Go 1.27.0, TinyGo 0.45.0, Node.js 22.12 or later and a C compiler for the native SQLite harness tests. The app's go.mod pins the Go modules to immutable review commits. On Linux amd64, install the matching CLI, packager and Worker scaffold from the Atoms CI build using the following commands in this checkout.

```sh
review=$(mktemp -d)
gh run download 47012150352 --repo AtomsPHP/atoms --name atoms-go-linux-amd64 --dir "$review"
(cd "$review" && sha256sum --check SHA256SUMS)
mkdir -p "$HOME/.local/bin"
tar -xzf "$review"/atoms-go-*-linux-amd64.tar.gz -C "$HOME/.local/bin" ./atoms-go ./atoms-packager
export PATH="$HOME/.local/bin:$PATH"
npm exec --yes --package="$(ls "$review"/atomsphp-runtime-cloudflare-*.tgz)" -- atoms-runtime-cloudflare init atoms-worker
npm ci --prefix atoms-worker
npm ci
npm run build
go build -o bin/mancala .
```

For a new checkout, create a private local configuration and generate a session key and a separate callback key. Keep the file across restarts.

```sh
umask 077
cp .env.example .env
bin/mancala key:generate
printf 'ATOMS_SHARED_SECRET=%s\n' "$(openssl rand -base64 32)" >> .env
bin/mancala migrate
set -a
. ./.env
set +a
atoms-go generate
atoms-go dev --port 18397
```

In a second terminal run `bin/mancala serve`. In a third terminal run `bin/mancala queue:work`. Open [the local game](http://127.0.0.1:18390) and share its game link with a separate browser session. Watch links preserve the available player seat.

## Verify

```sh
go test ./...
npm test
npx playwright install chromium
```

With the local Worker and Laravel server running, stop the separate queue worker and run `npm run test:live`. The test drains the queue itself to verify when a signed callback changes the lobby. It exercises separate player and observer sessions, ordered stone drops, stale moves, real eviction, reconnects, rate limiting and expiry. Set `CHROMIUM_PATH` to use an installed Chromium binary.

`npm run test:production` runs against the configured public HTTPS site and Go Worker. It creates one game with the normal expiry, checks that the second player triggers a queued lobby listing, joins an observer, compares the first move across browsers and reconnects the second player. The test uses browser sessions and needs no application credentials.

See the [production deployment guide](docs/deployment.md) for the Laravel Cloud application, MySQL database, queue process, domain and Worker settings.

The native app comes from the [Laravel for Go starter](https://github.com/laravel/go). The Vue interface and game acceptance flows come from the [MIT-licensed Rust Mancala demo](https://github.com/AtomsPHP/laravel-for-rust-mancala-demo). See LICENSE and LICENSE.md for attribution.
