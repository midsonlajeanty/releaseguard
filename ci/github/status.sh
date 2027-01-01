#!/usr/bin/env bash

rg_status_state() {
  if [ -n "${3:-}" ] && [ "$3" != "success" ] && [ -n "$1" ]; then
    echo failure
    return
  fi
  case "$1" in
    READY) echo success ;;
    READY_WITH_CONDITIONS) if [ "$2" = "true" ]; then echo failure; else echo success; fi ;;
    BLOCKED | INCONCLUSIVE) echo failure ;;
    *) echo error ;;
  esac
}

rg_status_description() {
  if [ ! -f "$1" ]; then
    echo "ReleaseGuard produced no result"
    return
  fi
  jq -r '"\(.gate.decision | gsub("_"; " ")) · \(if .score.overall == null then "n/a" else (.score.overall | round | tostring) end)/100 · coverage \(.score.coverage * 100 | round)%"' "$1" | cut -c1-140
}

rg_publishable() {
  if [ -n "$1" ] && [ "$1" != "$2" ]; then echo yes; else echo no; fi
}

rg_basic_auth() {
  printf 'x-access-token:%s' "$1" | base64 | tr -d '\n'
}
