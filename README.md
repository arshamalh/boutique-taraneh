# بوتیک ترانه — Boutique Taraneh

Online shop for [@boutique_taranehh](https://www.instagram.com/boutique_taranehh/):
women's, men's and kids' clothing, shipped from Arak across Iran.

- **Backend:** Go (standard library + `lib/pq`), Postgres. One binary that also
  serves the built frontend and proxies media from the object store.
- **Media:** photos and videos live in Garage (S3) in production, a local
  folder in development. Uploads are converted with ffmpeg: videos to 720p
  H.264 MP4 plus a poster frame (a 20 MB iPhone `.mov` becomes ~2.3 MB),
  large photos to 1600 px JPEG. Videos are self-hosted on purpose: YouTube
  is blocked in Iran.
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
internal/httpapi/    JSON API under /api, /media (Range-capable), SPA fallback
internal/objstore/   Store interface: Disk (dev) and a stdlib S3 client (SigV4)
internal/media/      ffmpeg conversion (video → mp4 + poster, photo → jpg)
internal/igimport/   Instagram "Download your information" export → draft products
internal/seed/       starter catalogue from seed/
web/                 SvelteKit app (embedded into the binary from web/build)
seed/                products.json (git) + media/ (git-ignored; lives in the bucket)
deploy/k8s/          boteland manifests: garage, app (+ ingress), nightly DB backup
deploy/*.sh          garage-init.sh (bucket + key), with-prod.sh (run a command locally against prod)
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

`seed/media/` is git-ignored. Ask for the files (or copy them from
whoever has them) and put them there; `make seed` reads them locally.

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
   `make ig-import-prod DIR=…` (production). Both run on your machine (install
   ffmpeg); production uploads go to Garage through a port-forward.

Every post and reel becomes a **draft** product with its photos/videos, the
caption as the description, and a category guessed from the caption. Running
the import again skips posts that are already there.

## Deploy to boteland

Same setup as Lea (see `~/projects/boteland/docs/onboarding-a-project.md`):
namespace `boutique-taraneh`, a database on the shared Postgres, images in zot,
and CI deploys every push to `main`.

One-time setup, from this repo, in this order:

```sh
export PROD_PG_PASSWORD=… ZOT_PASSWORD=…
make provision        # boteland-deploy skill: namespace, deployer SA, DB + role,
                      # Secret boutique-taraneh-db, zot-pull, GitHub secrets
make garage-init      # Secret garage, Garage StatefulSet, layout, bucket `media`,
                      # key → Secret boutique-taraneh-s3
make seed-upload      # seed/media/* → bucket (from this machine)
make k8s-validate     # dry-run every manifest against the cluster
```

`garage-init` must run before the first deploy: the app reads its bucket
credentials from `boutique-taraneh-s3`.

Point DNS for **taraneh.boteland.com** at the cluster (2.58.32.108). To use a
different domain, change it in `deploy/k8s/app.yaml` (Ingress and IngressRoute).

Then push to `main` (or `make deploy`), and once the pod is up:

```sh
make seed-prod                              # copies seed media inside the bucket
make admin-prod PHONE=09xxxxxxxxx NAME=ترانه
```

Day to day: `make ps`, `make logs`, `make garage-status`, `make rollback TAG=<sha>`,
`make psql`, `make db-backup` (dump to ./backups). The `db-backup` CronJob
dumps the database nightly at 03:00 Tehran time and keeps 30.

**Media backups are not set up yet.** Garage runs on one node with
`replication_factor = 1`, on `local-path-retain` volumes (data survives the
pod and the claim, not the disk). Add an off-server copy, e.g. a nightly
`rclone sync` CronJob from the bucket to a Hetzner Storage Box or B2.

## Configuration

| Env | Default | |
|---|---|---|
| `DATABASE_URL` | local docker DB | from Secret `boutique-taraneh-db` in production |
| `MEDIA_DIR` | `./data/media` | used only when `S3_ENDPOINT` is unset |
| `S3_ENDPOINT` | — | `http://garage:3900` in production |
| `S3_BUCKET`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` | — | Secret `boutique-taraneh-s3` |
| `S3_REGION` | `garage` | |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | — | used when `DATABASE_URL` is unset |
| `ADDR` | `:8080` | |
| `SECURE_COOKIES` | `false` | `true` behind HTTPS |
| `MAX_UPLOAD_MB` | `300` | per upload request |

## Later

- Payment gateway (Zarinpal / IDPay…): orders already carry `pending_payment`;
  add a `payments` table and a callback that moves the order to `paid`.
- SMS one-time codes instead of passwords (Kavenegar etc.).
- Shipping cost by province.
