-- Whether Hubble holds every ledger of the coverage gap, and how recent it is. Without this,
-- "no factory event from 4 to 23 November" in hubble-factory-events.csv could mean the index
-- has no data for those days rather than that nothing happened. Run in the BigQuery console
-- like hubble-factory-events.sql; the result is raw/hubble-ledger-completeness.csv. A part is
-- complete when `ledgers` equals `expected`, because ledger sequences have no holes.
SELECT 'gap 4-23 Nov' AS part, MIN(sequence) AS first_ledger, MAX(sequence) AS last_ledger,
       COUNT(*) AS ledgers, MAX(sequence) - MIN(sequence) + 1 AS expected
FROM `crypto-stellar.crypto_stellar.history_ledgers`
WHERE closed_at >= TIMESTAMP('2026-11-04') AND closed_at < TIMESTAMP('2026-11-24')
UNION ALL
SELECT 'since 1 Dec', MIN(sequence), MAX(sequence), COUNT(*), MAX(sequence) - MIN(sequence) + 1
FROM `crypto-stellar.crypto_stellar.history_ledgers`
WHERE closed_at >= TIMESTAMP('2026-12-01');
