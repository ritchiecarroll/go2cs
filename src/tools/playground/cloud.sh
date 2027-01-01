#!/usr/bin/env bash
# cloud.sh - Gbtc
# Copyright © 2026 The go2cs Authors. All rights reserved.
# SPDX-License-Identifier: AGPL-3.0-only
#
# The playground on Google Cloud Run, for the owner of the project to run in Google's Cloud Shell:
#   bash cloud.sh up <project> <go2cs version> [server options]   builds the container there and starts it, closed to the public
#   bash cloud.sh check <project>                                 measures and attacks it, then shows the day's count
#   bash cloud.sh view <project>                                  opens it on port 8080, for Cloud Shell's Web Preview
#   bash cloud.sh open <project> <go2cs version> <page> [server options]   starts a second one, open to all, for the page at that address
#   bash cloud.sh update <project> <go2cs version> <page> [server options]   for a new release: up, check, open; it stops at the first that fails
#   bash cloud.sh close <project>                                 removes the open one
#   bash cloud.sh down <project>                                  removes the closed one; the image and the count stay
# "up" can be run again: what is there already is used again, and a new version replaces the running one. So can "open".
# To double the day's limit for a while, run "open" with the option -daily=60000s, and without it to go back. An "update"
# in that time needs the option too, or the limit is the normal one again.
# A new version goes to the closed one first, and to everybody only after "check". The two share the day's count.
set -euo pipefail
cd "$(dirname "$0")"
usage() { sed -n '/^#   bash/s/^#   //p' cloud.sh; exit 2; }
[ $# -ge 2 ] || usage
DO=$1 P=$2 REGION=us-central1
shift 2
export CLOUDSDK_CORE_PROJECT=$P CLOUDSDK_CORE_DISABLE_PROMPTS=1
say() { printf '\n== %s\n' "$*"; }

logs() { gcloud run services logs read "${1:-playground}" --region $REGION --limit 40 --log-filter 'textPayload:*' || true; }

IMAGES=$REGION-docker.pkg.dev/$P/playground/server
# deploy <service> <version> <who may ask> [server options]
deploy() {
  local service=$1 image=$IMAGES:$2 who=$3 args="-count=firestore:playground" option
  shift 3
  for option in "$@"; do args+=",$option"; done
  gcloud run deploy "$service" --image "$image" --region $REGION --execution-environment gen2 --cpu 2 --memory 2Gi \
    --concurrency 16 --min-instances 0 --max-instances 3 --timeout 300 --cpu-throttling --cpu-boost \
    "$who" --service-account "playground-server@$P.iam.gserviceaccount.com" --args="$args" && return
  say "The server did not start. What it said:"
  sleep 15; logs "$service"
  return 1
}

# account <name> <what for> <role>: a service account that may do one thing.
account() {
  local mail="$1@$P.iam.gserviceaccount.com" try
  gcloud iam service-accounts describe "$mail" >/dev/null 2>&1 || gcloud iam service-accounts create "$1" --display-name "$2"
  for try in 1 2 3 4 5 6; do   # a new account is not known everywhere at once
    gcloud projects add-iam-policy-binding "$P" --member "serviceAccount:$mail" --role "$3" --condition None >/dev/null && return
    sleep 10
  done
  return 1
}

up() {
  [ $# -ge 1 ] || usage
  local version=$1 image=$IMAGES:$1
  shift
  say "1 of 5: Google's services this needs"
  gcloud services enable run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com firestore.googleapis.com iam.googleapis.com
  say "2 of 5: one account to build with, and one for the server, which may only use the database"
  account playground-builder "Builds the playground" roles/cloudbuild.builds.builder
  account playground-server "Runs the playground" roles/datastore.user
  say "3 of 5: a place for the container and one for the build's log, and the database for the day's count"
  gcloud storage buckets describe "gs://$P-playground-log" >/dev/null 2>&1 ||
    gcloud storage buckets create "gs://$P-playground-log" --location $REGION --uniform-bucket-level-access
  gcloud storage buckets add-iam-policy-binding "gs://$P-playground-log" \
    --member "serviceAccount:playground-builder@$P.iam.gserviceaccount.com" --role roles/storage.admin >/dev/null
  gcloud artifacts repositories describe playground --location $REGION >/dev/null 2>&1 ||
    gcloud artifacts repositories create playground --location $REGION --repository-format docker
  gcloud firestore databases describe --database '(default)' >/dev/null 2>&1 ||
    gcloud firestore databases create --database '(default)' --location $REGION --edition standard --type firestore-native
  say "4 of 5: the container (10 to 20 minutes, once for each version)"
  if gcloud artifacts docker images describe "$image" >/dev/null 2>&1 && [ -z "${REBUILD:-}" ]; then
    echo "It is there already. To build it again, put REBUILD=1 before the command."
  else
    sleep 30   # until the builder's role holds everywhere
    gcloud builds submit . --config cloudbuild.yaml --gcs-log-dir "gs://$P-playground-log/builds" --substitutions "_IMAGE=$image,_GO2CS=$version" || {
      say "The container was not built. The last lines of the build's log:"
      sleep 5
      log=$(gcloud storage ls -l "gs://$P-playground-log/builds/**" | grep 'gs://' | sort -k2 | tail -1 | awk '{print $NF}')
      gcloud storage cat "$log" | tail -80
      exit 1
    }
  fi
  say "5 of 5: the server, closed to the public, with at most 3 instances"
  deploy playground "$version" --no-allow-unauthenticated "$@" || exit 1
  say "It runs. Next: bash $0 check $P"
}

# The service answers only to the project's people. Google's proxy adds that proof to what is sent to port 8080.
proxy() {
  if ! command -v cloud-run-proxy >/dev/null; then
    sudo apt-get install -y -q google-cloud-cli-cloud-run-proxy >/dev/null 2>&1 || { sudo apt-get update -q && sudo apt-get install -y -q google-cloud-cli-cloud-run-proxy; } >/dev/null
  fi
  # In a group of its own: gcloud starts the proxy as its child, and both must end.
  setsid gcloud run services proxy playground --region $REGION --port 8080 &
  PROXY=$!
  trap 'kill -- -$PROXY 2>/dev/null || true' EXIT
  sleep 5
  say "The first answer, with the server's start in it"
  curl -fsS --max-time 120 -w '\n%{time_total} s\n' http://localhost:8080/api/health
}

check() {
  local failed=0 day
  proxy
  say "Speed, one program at a time"; python3 measure.py speed http://localhost:8080 1 7 || failed=1
  say "Speed, two at a time"; python3 measure.py speed http://localhost:8080 2 14 || failed=1
  say "Hostile programs"; python3 measure.py abuse http://localhost:8080 || failed=1
  say "Hostile programs, with async twins"; python3 measure.py abuse http://localhost:8080 twins || failed=1
  say "The day's count in the database"
  sleep 6; day=$(date -u +%F)
  curl -fsS -H @<(printf 'Authorization: Bearer %s' "$(gcloud auth print-access-token)") \
    "https://firestore.googleapis.com/v1/projects/$P/databases/(default)/documents/playground/$day" | grep integerValue || { echo "FAIL no count"; failed=1; }
  say "What the servers said, oldest first (\"warm after\" is the time one took to start)"; logs
  [ $failed = 0 ] && say "ALL CHECKS PASSED" || say "SOMETHING FAILED: see the lines with FAIL or BAD above"
  return $failed
}

view() {
  proxy
  say "Now click Web Preview (top right in Cloud Shell), then Preview on port 8080. Ctrl+C here ends it."
  wait $PROXY
}

open() {
  [ $# -ge 2 ] || usage
  local version=$1 page=$2 url
  shift 2
  gcloud artifacts docker images describe "$IMAGES:$version" >/dev/null || { say "There is no container for $version yet: run up and check first"; exit 1; }
  deploy play "$version" --allow-unauthenticated -page="$page" "$@" || exit 1
  url=$(gcloud run services describe play --region $REGION --format 'value(status.url)')
  sleep 10   # until the permission to ask holds
  say "It is open to all. Does it answer whom it should?"
  python3 measure.py public "$url" "$page" && say "ALL CHECKS PASSED. The server's address: $url" || { say "SOMETHING FAILED: see the lines with FAIL above. The server stays open until you run: bash $0 close $P"; exit 1; }
}

update() {
  [ $# -ge 2 ] || usage
  # The checks are one visitor who asks for a lot, for about 450 s in all. The day's count is shared, so what visitors have
  # used that day must not stop them.
  up "$1" -visitor=10h -daily=90000s
  check
  open "$@"
}

close() { gcloud run services delete play --region $REGION; }

down() { gcloud run services delete playground --region $REGION; }

case $DO in up | check | view | open | update | close | down) $DO "$@" ;; *) usage ;; esac
