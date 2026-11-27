#!/usr/bin/env bash
# One-time Garage setup for the shop (safe to re-run). Commands verified
# against Garage v2.6.0:
#   1. Secret `garage` (rpc secret + admin token), never printed
#   2. Garage's ConfigMap/Service/StatefulSet, waiting for the pod
#   3. layout: this single node, zone dc1
#   4. bucket `media`
#   5. key `boutique-app` with read/write on it → Secret boutique-taraneh-s3
set -euo pipefail

NS=boutique-taraneh
BUCKET=media
KEY_NAME=boutique-app
CAPACITY=${GARAGE_CAPACITY:-20G}
cd "$(dirname "$0")/.."

k() { kubectl -n "$NS" "$@"; }
g() { k exec garage-0 -- /garage -c /etc/garage/garage.toml "$@"; }

if ! k get secret garage >/dev/null 2>&1; then
	k create secret generic garage \
		--from-literal=GARAGE_RPC_SECRET="$(openssl rand -hex 32)" \
		--from-literal=GARAGE_ADMIN_TOKEN="$(openssl rand -base64 32)" >/dev/null
	echo "created Secret garage"
fi

k apply -f deploy/k8s/garage.yaml
k rollout status statefulset/garage --timeout=300s

if g status | grep -q "NO ROLE ASSIGNED"; then
	node=$(g node id -q | cut -d@ -f1)
	version=$(g layout show | sed -n 's/.*Current cluster layout version: \([0-9]*\).*/\1/p')
	g layout assign -z dc1 -c "$CAPACITY" "$node" >/dev/null
	g layout apply --version "$((version + 1))" >/dev/null
	echo "layout applied (node ${node:0:16}, $CAPACITY)"
fi

if ! g bucket info "$BUCKET" >/dev/null 2>&1; then
	g bucket create "$BUCKET" >/dev/null
	echo "created bucket $BUCKET"
fi

if ! k get secret "$NS-s3" >/dev/null 2>&1; then
	key_id="GK$(openssl rand -hex 12)"
	secret="$(openssl rand -hex 32)"
	g key import --yes -n "$KEY_NAME" "$key_id" "$secret" >/dev/null
	g bucket allow --read --write --owner "$BUCKET" --key "$KEY_NAME" >/dev/null
	k create secret generic "$NS-s3" \
		--from-literal=S3_BUCKET="$BUCKET" \
		--from-literal=S3_ACCESS_KEY_ID="$key_id" \
		--from-literal=S3_SECRET_ACCESS_KEY="$secret" >/dev/null
	echo "created key $KEY_NAME and Secret $NS-s3"
fi

g status | tail -n +2
echo "Garage ready."
