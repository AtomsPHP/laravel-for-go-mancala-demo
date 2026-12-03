# Production deployment

Laravel Cloud serves the native application and runs its database queue worker. Cloudflare hosts the compiled Go guests. The application database holds sessions, queue jobs, callback nonces and rate limits. Each game and the public lobby have their own Durable Object SQLite storage.

## Laravel Cloud

Use the Laravel Cloud CLI with an account that can manage the application. The AtomsPHP Laravel Cloud GitHub App must have access to `AtomsPHP/laravel-for-go-mancala-demo`. Cloud detects Laravel Go from the committed `go.mod` on `main`. The production application name is `mancala-go` in `us-east-2`.

For a first deployment, create the application. For subsequent deployments, select the existing application.

```sh
cloud application:create --name=mancala-go --source-provider=github \
  --repository=AtomsPHP/laravel-for-go-mancala-demo --region=us-east-2 --json -n
cloud environment:list mancala-go --name=production --fields=id,name --json -n
```

Set `env_id` to the production environment ID. Select the Go application's database and secret IDs from the two lists. The dedicated schema is `mancala_go`. The encrypted secret has key `ATOMS_SHARED_SECRET` and notes `Mancala Go production`.

```sh
cloud database:list "$mysql_cluster_id" --fields=id,name --json -n
cloud secret:list --fields=id,key,notes --json -n
cloud environment:update "$env_id" --branch=main --node-version=26 \
  --database-id="$go_database_id" --start-command='./app' \
  --build-command='npm ci --include=dev --no-audit && npm run build && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o app .' \
  --deploy-command='./app migrate --force' --json -n --force
cloud environment-secret:attach "$env_id" "$go_signing_secret_id" -n
```

Laravel Cloud supplies `APP_KEY`, `PORT` and the attached database's `DATABASE_URL`. Configure these application values on the Go environment:

```sh
while read -r key value; do
  cloud environment:variables "$env_id" --action=set --key="$key" --value="$value" -n --force
done <<'VARS'
APP_URL https://mancala-go.atomsphp.dev
ATOMS_ENDPOINT https://atoms-mancala-go-demo.dabernathy89.workers.dev
ATOMS_CALLBACK_NONCE_DRIVER database
ATOMS_CALLBACK_NONCE_NAMESPACE mancala-go-production
SESSION_DRIVER database
CACHE_STORE database
QUEUE_CONNECTION database
VARS
```

Choose the Go app instance. Configure the health probes and add one background process. The queue reads the Laravel database connection.

```sh
cloud instance:list "$env_id" --fields=id,name,type --json -n
cloud instance:update "$go_instance_id" --startup-probe=path=/up,tries=60 \
  --readiness-probe=path=/up --json -n --force
cloud background-process:list "$go_instance_id" --fields=id,type,command --json -n
cloud background-process:create "$go_instance_id" --type=custom \
  --command='./app queue:work database --sleep=1' --processes=1 --json -n
```

Register the subdomain once. Publish the exact DNS records requested by Laravel Cloud in the `atomsphp.dev` zone, using DNS-only routing. The hostname points to Laravel Cloud. Browser WebSockets use the separate Worker hostname.

```sh
cloud domain:create "$env_id" --name=mancala-go.atomsphp.dev --www-redirect=none \
  --cloudflare-strategy=dns --json -n
cloud domain:get "$go_domain_id" --fields=name,stage,actionRequired,sslStatus,hostnameStatus --json -n
cloud domain:verify "$go_domain_id" --json -n
```

## Cloudflare Worker

Run these commands from the app root with the pinned CLI, compiler and Worker scaffold installed. Set the Worker's `ATOMS_SHARED_SECRET` to the same base64 value held by the Go environment. The secret command reads its value from standard input. The production entry in `atoms.json` sets the Worker name and signed HTTPS callback URL.

```sh
atoms-go generate
atoms-go build
atoms-go deploy --env production --dry-run
atoms-go deploy --env production
atoms-go secrets --env production put ATOMS_SHARED_SECRET < "$signing_secret_file"
atoms-go status --env production
```

## Deploy and verify

```sh
cloud deploy mancala-go production --no-wait -n
cloud deploy:monitor mancala-go production -n
cloud command:run "$env_id" --cmd='./app migrate:status' -n
curl --fail --silent --show-error https://mancala-go.atomsphp.dev/up
npm ci
npx playwright install chromium
npm run test:production
```

The production browser check creates a game, waits for both player seats, discovers it through the queued lobby update, opens a spectator session, checks all three receive the same move and reconnects the second player at the same revision. It prints the game URL and observed revision.

[Laravel Cloud's Laravel Go deployment guide](https://cloud.laravel.com/docs/deploy-guides/laravel-go)
