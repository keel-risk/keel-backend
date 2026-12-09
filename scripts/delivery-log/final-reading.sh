#!/usr/bin/env bash
#
# final-reading.sh
#
# The host's half of the delivery log's final reading (README.md, "The final
# reading, after the sprint"), done by the host itself so that it does not wait
# on anyone remembering the date. keel-delivery-log-final.timer runs it once, at
# 2026-12-19T00:30:00Z, and it writes three files and their hashes into one
# directory that can be copied off the host at any time after:
#
#   delivery-summary-final.json    summarize.py over the whole log
#   transitions-sprint-final.csv   export.sql in keel-prod-postgres, READ ONLY
#   delivery-log-final.tgz         the log directory as it stands
#   SHA256SUMS, run.log
#
# Read only. It stops nothing and writes nowhere but its output directory. It
# refuses to run before NOT_BEFORE, so a manual run cannot make an early reading
# that looks final, and refuses to overwrite a reading already made. The window
# is cut at the sprint's end by crosscheck.py --until afterwards, not here, so
# the log running on past 18 December changes nothing.
#
# export.sql is the copy installed beside this script from origin/main (the
# install is in scripts/deploy/keel-delivery-log-final.service), so the run does
# not depend on git or the checkout on the day. Its hash goes into run.log.
#
# Every path can be overridden from the environment, which is how it is tested
# off the host.
set -euo pipefail

DIR=${DIR:-/srv/app/keel/delivery-log}
OUT=${OUT:-$DIR/final}
CONTAINER=${CONTAINER:-keel-prod-postgres}
NOT_BEFORE=${NOT_BEFORE:-2026-12-19T00:30:00Z}

now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
# ISO 8601 in UTC with the same layout compares correctly as text.
if [[ "$now" < "$NOT_BEFORE" ]]; then
  echo "final-reading: it is $now, before $NOT_BEFORE; nothing done" >&2
  exit 1
fi
if [[ -e "$OUT/SHA256SUMS" ]]; then
  echo "final-reading: $OUT already holds a reading; nothing done" >&2
  exit 1
fi

mkdir -p "$OUT"
log() { echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*" | tee -a "$OUT/run.log"; }

log "start; logger service: $(systemctl is-active keel-delivery-log 2>/dev/null || echo unknown)"
log "export.sql sha256 $(sha256sum "$DIR/export.sql" | cut -d' ' -f1)"

python3 -I "$DIR/summarize.py" "$DIR/log" --json "$OUT/delivery-summary-final.json" >>"$OUT/run.log"
log "summary written"

docker exec -i "$CONTAINER" sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -X -q -v ON_ERROR_STOP=1' \
  <"$DIR/export.sql" >"$OUT/transitions-sprint-final.csv"
rows=$(($(wc -l <"$OUT/transitions-sprint-final.csv") - 1))
if ((rows < 1)); then
  log "export holds no transitions; stopping"
  exit 1
fi
log "export: $rows transition(s)"

tar -czf "$OUT/delivery-log-final.tgz" -C "$DIR" log
log "log archived"

(cd "$OUT" && sha256sum delivery-summary-final.json transitions-sprint-final.csv delivery-log-final.tgz >SHA256SUMS)
chmod 644 "$OUT"/*
log "done"
