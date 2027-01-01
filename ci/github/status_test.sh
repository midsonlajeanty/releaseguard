#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/status.sh"

fail=0
check() {
  if [ "$1" != "$2" ]; then
    echo "FAIL: $3: got '$1', want '$2'"
    fail=1
  fi
}

check "$(rg_status_state READY false)" success "READY"
check "$(rg_status_state READY_WITH_CONDITIONS false)" success "conditions, not strict"
check "$(rg_status_state READY_WITH_CONDITIONS true)" failure "conditions, strict"
check "$(rg_status_state BLOCKED false)" failure "BLOCKED"
check "$(rg_status_state INCONCLUSIVE false)" failure "INCONCLUSIVE"
check "$(rg_status_state "" false)" error "no decision"
check "$(rg_status_state READY false failure)" failure "READY but the gate step failed"
check "$(rg_status_state READY false success)" success "READY and the gate step passed"
check "$(rg_publishable releaseguard-badges main)" yes "dedicated branch"
check "$(rg_publishable main main)" no "default branch"
check "$(rg_publishable "" main)" no "empty branch"
check "$(rg_basic_auth abc)" "$(printf 'x-access-token:abc' | base64 | tr -d '\n')" "basic auth"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '{"gate":{"decision":"READY_WITH_CONDITIONS"},"score":{"overall":82.4,"coverage":0.854}}' > "$tmp/r.json"
desc=$(rg_status_description "$tmp/r.json")
check "$desc" "READY WITH CONDITIONS · 82/100 · coverage 85%" "description"
[ "${#desc}" -le 140 ] || { echo "FAIL: description longer than 140"; fail=1; }
printf '{"gate":{"decision":"INCONCLUSIVE"},"score":{"overall":null,"coverage":0.2}}' > "$tmp/n.json"
check "$(rg_status_description "$tmp/n.json")" "INCONCLUSIVE · n/a/100 · coverage 20%" "no score"
check "$(rg_status_description "$tmp/missing.json")" "ReleaseGuard produced no result" "no report"

exit "$fail"
