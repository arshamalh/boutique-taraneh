# بوتیک ترانه — Boutique Taraneh

Online shop for [@boutique_taranehh](https://www.instagram.com/boutique_taranehh/):
women's, men's and kids' clothing, shipped from Arak across Iran.

- **Backend:** Go (standard library + `lib/pq`), Postgres. One binary that also
  serves the built frontend and the uploaded media.
- **Frontend:** SvelteKit (Svelte 5), client-rendered, Persian/RTL. The look
  follows Polène: cream paper, black type, large portrait imagery, lots of
  space. Wheat gold and the wolf-head logo come from the shop's own photos.
- **Payments:** not built yet. Orders are saved as *pending payment* and the
  customer is asked to message the shop. The admin marks them paid / shipped /
  delivered (cancelling returns the stock).

## Layout

```
cmd/boutique/        serve | migrate | create-admin | seed | import-instagram
internal/db/         connection + embedded SQL migrations (run on start)
internal/store/      products, variants (size/colour/stock), media, users, orders
internal/httpapi/    JSON API under /api, /media files, SPA fallback
internal/igimport/   Instagram "Download your information" export → draft products
internal/seed/       starter catalogue from seed/
web/                 SvelteKit app (embedded into the binary from web/build)
seed/                the shop's photos and reel + products.json
deploy/k8s/          boteland manifests (app, media volume, ingress, nightly backup)
```

## Run locally

Needs Go 1.24+, Node 22+ and Docker.

```sh
make run                      # Postgres in Docker, builds the UI, serves :8080
make seed                     # starter products (photos + reel) — no price/stock yet
make admin PHONE=09xxxxxxxxx NAME=ترانه
make run-web                  # optional: hot-reloading UI on :5173 (proxies /api)
make test
```

The first `make` runs `go mod tidy`, which writes `go.sum`. Commit it; the
Docker build needs it.

Admin is at `/admin`: products (price, sizes/colours/stock, photos and
videos, draft/active, featured on the home page) and orders.

Seeded products start **active with no price**: they show "قیمت به‌زودی"
and can't be ordered until a price and stock are set in the admin.

## Instagram photos and reels

Instagram doesn't allow bulk downloading from the website, but the account
owner can export everything:

1. In the Instagram app: *Accounts Center → Your information and permissions →
   Download your information → Some of your information → Media*.
   Format **JSON**, media quality **High**.
2. Unzip the file Instagram sends you.
3. `make ig-import DIR=~/Downloads/instagram-boutique_taranehh-…` (local), or
   `make ig-import-prod DIR=…` (production).

Every post and reel becomes a **draft** product with its photos/videos, the
caption as the description, and a category guessed from the caption. Running
the import again skips posts that are already there.

## Deploy to boteland

Same setup as Lea (see `~/projects/boteland/docs/onboarding-a-project.md`):
namespace `boutique-taraneh`, a database on the shared Postgres, images in zot,
and CI deploys every push to `main`.

One-time setup, from this repo:

```sh
export PROD_PG_PASSWORD=… ZOT_PASSWORD=…
make provision        # boteland-deploy skill: namespace, deployer SA, DB + role,
                      # Secret boutique-taraneh-db, zot-pull, GitHub secrets
make k8s-validate     # dry-run the manifests against the cluster
```

Point DNS for **taraneh.boteland.com** at the cluster (2.58.32.108). To use a
different domain, change it in `deploy/k8s/app.yaml` (Ingress and IngressRoute).

Then push to `main` (or `make deploy`), and once the pod is up:

```sh
make seed-prod
make admin-prod PHONE=09xxxxxxxxx NAME=ترانه
```

Day to day: `make ps`, `make logs`, `make rollback TAG=<sha>`, `make psql`,
`make db-backup` (dump to ./backups). The `db-backup` CronJob dumps the
database nightly at 03:00 Tehran time and keeps 30 dumps. Media lives on the
`media` volume (local-path-retain, 10 Gi). The nightly job doesn't back it up.

## Configuration

| Env | Default | |
|---|---|---|
| `DATABASE_URL` | local docker DB | from Secret `boutique-taraneh-db` in production |
| `MEDIA_DIR` | `./data/media` | `/data/media` (volume) in production |
| `ADDR` | `:8080` | |
| `SECURE_COOKIES` | `false` | `true` behind HTTPS |
| `MAX_UPLOAD_MB` | `300` | per upload request |

## Later

- Payment gateway (Zarinpal / IDPay…): orders already carry `pending_payment`;
  add a `payments` table and a callback that moves the order to `paid`.
- SMS one-time codes instead of passwords (Kavenegar etc.).
- Shipping cost by province.
