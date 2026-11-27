.PHONY: deps web run run-web dev-db seed admin test build \
	provision garage-init garage-status k8s-validate k8s-apply deploy deploy-watch ps logs rollback \
	seed-upload seed-prod admin-prod ig-import ig-import-prod psql db-tunnel db-backup-now db-backup

APP := boutique-taraneh
DB  := boutique_taraneh

# --- Local --------------------------------------------------------------------
# `make run` = Postgres in Docker + built shop on http://localhost:8080.
# `make run-web` in a second terminal gives a hot-reloading UI on :5173.
# Locally, media goes to ./data/media (no S3_ENDPOINT); install ffmpeg
# (`brew install ffmpeg`) to get the same video/photo conversion as production.

export DATABASE_URL ?= postgres://boutique:boutique@localhost:5432/boutique?sslmode=disable
export MEDIA_DIR    ?= ./data/media

go.sum: go.mod
	go mod tidy

deps: go.sum web/node_modules

web/node_modules: web/package-lock.json
	cd web && npm ci
	@touch web/node_modules

web: web/node_modules
	cd web && npm run build

dev-db:
	docker compose up -d postgres
	@until docker compose exec -T postgres pg_isready -U boutique -q; do sleep 1; done

run: go.sum dev-db web
	go run ./cmd/boutique

run-web: web/node_modules
	cd web && npm run dev

# Starter catalogue from seed/ (products.json + the photos and reel in
# seed/media/, which is git-ignored). Safe to re-run.
seed: go.sum dev-db
	go run ./cmd/boutique seed -dir ./seed

# make admin PHONE=09xxxxxxxxx NAME=ترانه   (asks for the password)
admin: go.sum dev-db
	@test -n "$(PHONE)" || (echo "Usage: make admin PHONE=09xxxxxxxxx [NAME=...]"; exit 1)
	@read -s -p "Password (8+ chars): " pw; echo; \
	ADMIN_PASSWORD="$$pw" go run ./cmd/boutique create-admin -phone '$(PHONE)' -name '$(NAME)'

# make ig-import DIR=~/Downloads/instagram-boutique_taranehh-2026-11-27
ig-import: go.sum dev-db
	@test -n "$(DIR)" || (echo "Usage: make ig-import DIR=<unzipped Instagram export>"; exit 1)
	go run ./cmd/boutique import-instagram -dir '$(DIR)'

test: go.sum web
	go vet ./...
	go test ./...
	cd web && npm run check

build: go.sum web
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o boutique ./cmd/boutique

# --- Production (boteland k3s) --------------------------------------------------
# kubectl uses boteland's admin kubeconfig; override in an untracked deploy.mk.

-include deploy.mk
KUBECONFIG ?= $(HOME)/projects/boteland/.kube/boteland-k3s.yaml
export KUBECONFIG
SKILL ?= $(HOME)/.claude/skills/boteland-deploy/scripts
K := kubectl -n $(APP)

# One-time: namespace, CI deployer account, database + role on the shared
# Postgres (Secret boutique-taraneh-db), zot pull secret and retention policy,
# then the GitHub secrets for CI. Needs PROD_PG_PASSWORD and ZOT_PASSWORD in
# the environment. Safe to re-run.
provision:
	@test -n "$$PROD_PG_PASSWORD" -a -n "$$ZOT_PASSWORD" || (echo "Set PROD_PG_PASSWORD and ZOT_PASSWORD first"; exit 1)
	$(SKILL)/provision.sh $(APP)
	$(SKILL)/github-secrets.sh $(APP)

# One-time, after provision and before the first deploy: Garage's own Secret,
# Garage itself, its layout, the `media` bucket and the app's key (Secret
# boutique-taraneh-s3). Safe to re-run.
garage-init:
	deploy/garage-init.sh

garage-status:
	$(K) exec garage-0 -- /garage -c /etc/garage/garage.toml status
	$(K) exec garage-0 -- /garage -c /etc/garage/garage.toml bucket info media

# Checks the manifests against the real API server without changing anything.
k8s-validate:
	for f in deploy/k8s/*.yaml; do sed s/__IMAGE_TAG__/x/ $$f | kubectl apply --dry-run=server -f - || exit 1; done

# Normal deploys run on every push to main; this applies a CI-built tag by hand.
k8s-apply:
	@test -n "$(TAG)" || (echo "Usage: make k8s-apply TAG=<commit sha>"; exit 1)
	for f in garage app backup; do sed "s/__IMAGE_TAG__/$(TAG)/" deploy/k8s/$$f.yaml; echo ---; done | kubectl apply -f -
	$(K) rollout status deploy/app --timeout=300s

deploy:
	gh workflow run deploy.yml --ref main

deploy-watch:
	gh run watch $$(gh run list --workflow deploy.yml --limit 1 --json databaseId -q '.[0].databaseId')

ps:
	$(K) get pods,pvc,ingress,certificate,cronjobs

logs:
	$(K) logs -f --tail 200 deploy/app

rollback:
	@test -n "$(TAG)" || (echo "Usage: make rollback TAG=<commit sha>"; exit 1)
	$(K) set image deploy/app app=registry.boteland.com/$(APP)/app:$(TAG)

# Puts seed/media/* into the bucket (under seed/) from this machine.
seed-upload: go.sum
	deploy/with-prod.sh go run ./cmd/boutique seed-upload -dir ./seed

# Creates the seed products in production, copying their media inside the bucket.
seed-prod:
	$(K) exec deploy/app -- /app/boutique seed -dir /app/seed

# make admin-prod PHONE=09xxxxxxxxx NAME=ترانه
admin-prod:
	@test -n "$(PHONE)" || (echo "Usage: make admin-prod PHONE=09xxxxxxxxx [NAME=...]"; exit 1)
	@read -s -p "Password (8+ chars): " pw; echo; \
	$(K) exec deploy/app -- /app/boutique create-admin -phone '$(PHONE)' -name '$(NAME)' -password "$$pw"

# Imports an unzipped Instagram export into production from this machine:
# ffmpeg converts the reels here (needs ffmpeg installed), then uploads go
# straight to Garage through a port-forward.
ig-import-prod: go.sum
	@test -n "$(DIR)" || (echo "Usage: make ig-import-prod DIR=<unzipped Instagram export>"; exit 1)
	@command -v ffmpeg >/dev/null || (echo "Install ffmpeg first (brew install ffmpeg)"; exit 1)
	deploy/with-prod.sh go run ./cmd/boutique import-instagram -dir '$(DIR)'

# The shop's database lives on boteland's shared server (btl-core).
psql:
	kubectl -n btl-core exec -it postgres-0 -- psql -U $(DB) -d $(DB)

DB_TUNNEL_PORT ?= 15432
db-tunnel:
	@echo "postgres://$(DB):<DB_PASSWORD from secret $(APP)-db>@localhost:$(DB_TUNNEL_PORT)/$(DB)  (Ctrl+C to close)"
	kubectl -n btl-core port-forward svc/postgres $(DB_TUNNEL_PORT):5432

db-backup-now:
	$(K) create job --from=cronjob/db-backup backup-$$(date +%Y%m%d-%H%M%S)

# A fresh dump on this machine (./backups), an off-server copy.
db-backup:
	@mkdir -p backups
	kubectl -n btl-core exec postgres-0 -- pg_dump -U $(DB) -Fc $(DB) > backups/$(APP)-$$(date +%Y%m%d-%H%M%S).dump
	@ls -lh backups | tail -1
