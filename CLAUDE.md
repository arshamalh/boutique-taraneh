# Boutique Taraneh

Online shop for Arsham's sister's clothing business in Iran
(Instagram [@boutique_taranehh](https://www.instagram.com/boutique_taranehh/),
ships from Arak; women's, men's, kids' clothing, sleepwear, scarves,
accessories). Persian / RTL. Hosted on the boteland k3s cluster like Lea
(`~/projects/lea`, `~/projects/boteland/docs/onboarding-a-project.md`).
README.md has the commands; this file has the context and decisions.

## Status (2026-11-27)

Built and verified, **not deployed yet**. Commits so far: `init.` (first
version, still with media on a disk volume and `seed/media` tracked) and
`Add go.sum so CI can build`. The Garage switch is in the working tree,
uncommitted.

Verified in a sandbox: `go vet`/`go test` pass, `svelte-check` 0 errors /
0 warnings, the app ran against Postgres 16 + **Garage 2.6.0** (built from
crates.io there): 31 end-to-end API checks pass (auth, roles, Persian
slugs, stock reservation, over-stock 409, price-0 not orderable, cancel
restocks, search escaping, uploads, SPA fallback), the S3 client passes
`TestS3` against real Garage (put/head/copy/range GET/delete), and a 20 MB
iPhone `.mov` uploaded through the admin became a 2.3 MB MP4 + poster in
~10 s with Range requests working. `deploy/garage-init.sh` uses exactly the
Garage CLI commands that were run there. Not verified: the Docker build,
the k8s manifests against the real cluster (`make k8s-validate`), CI.

### Next steps (in order)

1. Review and commit the Garage switch. `seed/media/` was committed in
   `init.` and is now in `.gitignore`: run `git rm -r --cached seed/media`
   so it stops being tracked (the files stay on disk; they're needed by
   `make seed` and `make seed-upload`). Delete the `_to_delete/` folder
   (sync archives from the chat session).
2. `make test` locally (needs `npm ci` in web/ and Docker for Postgres).
3. `make provision` (boteland-deploy skill, needs `PROD_PG_PASSWORD` and
   `ZOT_PASSWORD`), `make garage-init`, `make seed-upload`, `make k8s-validate`.
4. DNS: `taraneh.boteland.com` → 2.58.32.108 (domain is an assumption;
   change it in `deploy/k8s/app.yaml` if Arsham wants another).
5. Push to `main` → CI deploys. Then `make seed-prod`, `make admin-prod PHONE=…`.
6. Later: off-server media backup (rclone CronJob), payment gateway, SMS
   login codes, shipping cost by province.

## Decisions and why

- **Design**: Arsham picked Polène (polene-paris.com) as the reference: warm
  cream paper, black type, large portrait imagery, two-panel hero, hover
  swaps to the second photo, sticky product info. Brand: a yellow badge
  with a geometric (low-poly) **wolf head** logo, and **wheat** as the theme
  (a wheat sheaf appears in every product photo). `WolfMark.svelte` is a
  hand-drawn approximation of the logo — swap in the original artwork if
  Arsham provides it. `Wheat.svelte` is the stalk ornament (`sway` prop).
  **Redesign (2026-11-27, approved from a canvas proposal)**: "glass, a little
  leather, wheat". Cream paper stays the ground; `.glass` (frosted, over
  photos and the drifting colour blobs on `body::before/::after`) is the UI
  layer; `.leather` + `.stitch` (pure CSS) only on the announcement strip,
  cart button, home story band, product shipping note — keep it a garnish.
  Pills (999px radius) everywhere, 24–32px radii on media. Motion: each
  element enters from its own direction via `use:reveal` (`lib/reveal.ts`,
  IntersectionObserver + `[data-reveal]` CSS, no animation library); one
  easing `--ease`; `prefers-reduced-motion` turns it all off.
  `Marquee.svelte` repeats its content 4× and is laid out LTR on purpose (in
  an RTL parent the overflowing track pins right and the loop shows a gap);
  inside a grid, give its column `minmax(0, 1fr)` or the page grows wide.
  Phones get a glass bottom tab bar (in `Header.svelte`). Colour swatches
  come from `colorHex()` in `format.ts` (unknown names fall back to text).
  Colours in `web/src/app.css` (`--wheat` ornaments only, `--leather`,
  `--accent` = logo yellow, tiny accents). Fonts are self-hosted
  (@fontsource Vazirmatn 200–600 + Cormorant Garamond italic for Latin
  accents): Google Fonts is unreliable from Iran.
- **Videos are self-hosted, never YouTube**: YouTube is blocked in Iran and
  most customers won't have a VPN. Aparat was the alternative; Arsham chose
  Garage.
- **Garage only for this shop** (its own StatefulSet in the
  `boutique-taraneh` namespace, not shared boteland infra) — Arsham's call.
  Single node, `replication_factor = 1`, SQLite metadata (survives unclean
  shutdowns), binds `0.0.0.0` (Garage panicked binding `[::]` where IPv6 is
  off). Image `dxflrs/garage:v2.6.0`. Readiness is a TCP check because
  `/health` returns 503 until the layout is applied.
- **Media goes through the app** (`/media/<key>` proxies to the bucket with
  Range/ETag passthrough, `Cache-Control: immutable`) rather than a public
  Garage web endpoint: one domain, and keys stay unguessable.
- **No AWS SDK**: `internal/objstore/s3.go` is a small SigV4 client
  (path-style, SHA-256 payload hashes). Keys are restricted to
  `[a-z0-9._-/]` (`ValidKey`) so signing never deals with escaping.
- **ffmpeg** (static build `mwader/static-ffmpeg:7.1.1` in the image, like
  Lea's pyutils): videos → H.264 CRF 26, short side ≤ 720, ≤ 30 fps, AAC 96k,
  faststart, + poster at 1 s; photos > 400 KB → ≤ 1600 px JPEG unless the
  result is bigger or the JPEG has an EXIF rotation (ffmpeg would drop it).
  One conversion at a time (mutex). Without ffmpeg (local dev), originals
  are stored as-is.
- **Seed media is not in git or the image**: `seed/products.json` is;
  `boutique seed-upload` puts `seed/media/*` in the bucket under `seed/`;
  `boutique seed` copies `seed/<file>` → `products/<id>/…` inside the bucket
  (or reads the local folder if present). Seeded products are active with
  **price 0** ("قیمت به‌زودی"), stock 0; price 0 can't be ordered.
- **Prod jobs run locally**: `deploy/with-prod.sh` port-forwards Garage and
  the shared Postgres (btl-core), reads credentials from the Secrets into
  env, and runs the command — so Instagram imports transcode on Arsham's
  Mac, not the 2-core server.
- **Instagram**: bulk download from the website is blocked/against ToS; the
  path is the account owner's "Download your information" export (JSON),
  imported with `boutique import-instagram` (fixes Instagram's mojibake
  UTF-8, guesses categories from Persian keywords, idempotent via
  `products.source_ref`).
- **Payments postponed**: orders are `pending_payment`; the customer is told
  to message the shop on Instagram; the admin moves orders paid → shipped →
  delivered (cancel restocks). Add a `payments` table + gateway callback later.
- **Auth**: phone (normalized to `09xxxxxxxxx`, Persian digits accepted) +
  password (PBKDF2-SHA256 600k, stdlib), DB sessions (sha256 of the cookie
  token), HttpOnly SameSite=Lax cookie, in-memory rate limit on login/register.
- **Shared Postgres limits**: role capped at 10 connections, so the pool is 5.
- **Frontend**: SvelteKit 2 + adapter-static, client-rendered (`ssr = false`),
  embedded into the binary (`web/embed.go`, `//go:embed all:build` — build the
  web first or `go build` fails). Unlike Lea (plain Vite + hash routes), it
  uses path routes, and the Go SPA handler falls back to `index.html`.

## Layout

- `cmd/boutique` — subcommands: serve (default), migrate, create-admin,
  seed, seed-upload, import-instagram.
- `internal/db` — `database/sql` + `lib/pq`; embedded `migrations/NNNN_*.sql`
  applied in order at start under an advisory lock (`schema_migrations`).
- `internal/store` — categories, products (+ variants by size/colour with
  stock), media (`path` and `poster_path` are object keys), users, sessions,
  orders (prices taken from the DB, `FOR UPDATE` on variants).
- `internal/httpapi` — stdlib `ServeMux` patterns; `/api/*` JSON with Persian
  error messages; `/api/admin/*` needs `is_admin`.
- `internal/objstore`, `internal/media`, `internal/seed`, `internal/igimport`.
- `web/` — routes: `/`, `/shop/[[category]]`, `/product/[slug]`, `/checkout`,
  `/account`, `/admin` (products, product editor with media upload, orders).
  Cart in localStorage. `npm run check` must stay at 0 errors / 0 warnings.
- `deploy/k8s/garage.yaml`, `app.yaml` (Deployment is stateless,
  RollingUpdate, `/tmp` emptyDir for uploads, 1 Gi limit for ffmpeg),
  `backup.yaml` (nightly `pg_dump` of the shop's DB on the shared server).
  CI (`.github/workflows/deploy.yml`) applies garage, app, backup with
  `__IMAGE_TAG__` → sha, as the deployer SA from `make provision`.

## Conventions

- Arsham's commits: **no AI attribution** (no Co-Authored-By / session
  trailers).
- Stdlib first; the only Go dependency is `lib/pq`.
- No comments unless they explain a non-obvious why.
- Before calling something done: `make test` (go vet, go test, svelte-check).
  `TestS3` runs only with `S3_TEST_ENDPOINT`/`S3_TEST_BUCKET`/`S3_TEST_KEY`/
  `S3_TEST_SECRET` set (a local Garage).
- Production debugging follows Lea's rules: read-only unless asked, never
  print Secret values (`boutique-taraneh-db`, `boutique-taraneh-s3`,
  `garage`), never delete Garage's `meta-garage-0`/`data-garage-0` claims.
