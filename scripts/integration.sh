#!/usr/bin/env bash
# Integration test: build the server with coverage instrumentation, drive it
# over HTTP, stop it cleanly, and leave its coverage data in $GOCOVERDIR.
set -euo pipefail

covdir=${1:-.cover/integration}
addr=127.0.0.1:${PORT:-18080}
base=http://$addr

rm -rf "$covdir" && mkdir -p "$covdir" bin
go build -cover -coverpkg=./... -o bin/bookmarks ./cmd/bookmarks

GOCOVERDIR=$covdir bin/bookmarks -addr "$addr" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT

for _ in $(seq 50); do
  curl -fsS "$base/healthz" >/dev/null 2>&1 && break
  sleep 0.1
done

expect() { # expect <status> <curl args...>
  local want=$1; shift
  local got
  got=$(curl -sS -o /dev/null -w '%{http_code}' "$@")
  if [[ $got != "$want" ]]; then
    echo "FAIL: curl $* -> $got, want $want" >&2
    exit 1
  fi
  echo "ok   $want curl $*"
}

json=(-H 'Content-Type: application/json')
expect 201 "${json[@]}" -X POST "$base/bookmarks" -d '{"url":"https://go.dev","title":"Go","tags":["go","lang"],"visibility":"public"}'
expect 201 "${json[@]}" -X POST "$base/bookmarks" -d '{"url":"https://pkg.go.dev","title":"Go packages","tags":["go"]}'
expect 409 "${json[@]}" -X POST "$base/bookmarks" -d '{"url":"https://go.dev","title":"Again"}'
expect 400 "${json[@]}" -X POST "$base/bookmarks" -d '{"url":"https://example.com","title":"","tags":[]}'
expect 200 "$base/bookmarks?tag=go"
expect 200 "$base/bookmarks/2"
expect 204 -X DELETE "$base/bookmarks/2"
expect 404 "$base/bookmarks/2"
expect 400 "$base/bookmarks/abc"
expect 200 "$base/metrics"

kill -TERM "$pid"
wait "$pid"
trap - EXIT
echo "integration coverage written to $covdir"
