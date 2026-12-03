-- The band transitions of the sprint, for scripts/delivery-replay. Run on the host:
--
--   docker exec -i keel-prod-postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -X -q -v ON_ERROR_STOP=1' \
--     < export.sql > transitions.csv
--
-- READ ONLY, and the transaction says so. The CTE is store.Transitions
-- (internal/store/transitions.go) with its two parameters written in: methodology
-- 1.0.8-draft, and the sprint's first moment, 2026-11-21T00:00:00Z (DEC-031 4.3). If
-- either moves, change both here and say so in the evidence. Times are written as
-- RFC 3339 in UTC, flags joined by ';', so the CSV needs no Postgres to read.
BEGIN READ ONLY;
COPY (
    WITH start AS (
        SELECT asset_id, max(ledger_seq) AS from_seq
          FROM metrics
         WHERE data_source = 'horizon' AND methodology_version = '1.0.8-draft'
           AND ledger_closed_at < '2026-11-21T00:00:00Z'
         GROUP BY asset_id
    ), series AS (
        SELECT m.asset_id, m.ledger_seq, m.ledger_closed_at, m.computed_at, m.band, m.flags,
               lag(m.ledger_seq)       OVER w AS prev_seq,
               lag(m.ledger_closed_at) OVER w AS prev_closed,
               lag(m.computed_at)      OVER w AS prev_computed,
               lag(m.band)             OVER w AS prev_band
          FROM metrics m
          LEFT JOIN start st ON st.asset_id = m.asset_id
         WHERE m.data_source = 'horizon' AND m.methodology_version = '1.0.8-draft'
           AND m.ledger_seq >= COALESCE(st.from_seq, 0)
        WINDOW w AS (PARTITION BY m.asset_id ORDER BY m.ledger_seq)
    )
    SELECT a.code, COALESCE(a.issuer, '') AS issuer, a.type,
           a.quote_code, COALESCE(a.quote_issuer, '') AS quote_issuer, a.quote_type,
           '1.0.8-draft' AS methodology_version,
           s.prev_seq AS earlier_ledger,
           to_char(s.prev_closed   AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS earlier_closed,
           to_char(s.prev_computed AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS earlier_computed,
           s.prev_band AS earlier_band,
           s.ledger_seq AS later_ledger,
           to_char(s.ledger_closed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS later_closed,
           to_char(s.computed_at      AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS later_computed,
           s.band AS later_band,
           array_to_string(s.flags, ';') AS flags
      FROM series s
      JOIN assets a ON a.id = s.asset_id
     WHERE s.prev_band IS NOT NULL AND s.prev_band <> s.band
       AND s.ledger_closed_at >= '2026-11-21T00:00:00Z'
     ORDER BY s.ledger_closed_at, a.code, a.issuer NULLS FIRST, s.ledger_seq
) TO STDOUT WITH (FORMAT csv, HEADER);
COMMIT;
