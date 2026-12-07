-- Every event the Blend v2 pool factory has emitted, from Hubble, SDF's public BigQuery copy
-- of the ledger. Independent of stellar.expert (the census source) and of Soroban RPC
-- (which keeps about seven days).
--
-- Run in the BigQuery console (https://console.cloud.google.com/bigquery). A Google account
-- in the free sandbox is enough. Check the bytes estimate in the top right before running.
-- Export the result with Save results > CSV (local file) as raw/hubble-factory-events.csv,
-- then from the repository root:
--   python3 docs/evidences/2026-12-07-blend-pool-coverage/compare_hubble.py
--
-- No topic filter: every factory event is returned, so a pool announced under a topic other
-- than `deploy` would still be visible. The factory was installed in April 2025; the date
-- bound only limits the partitions scanned.
SELECT
  ledger_sequence,
  closed_at,
  transaction_hash,
  successful,
  topics_decoded,
  data_decoded
FROM `crypto-stellar.crypto_stellar.history_contract_events`
WHERE contract_id = 'CDSYOAVXFY7SM5S64IZPPPYB4GVGGLMQVFREPSQQEZVIWXX5R23G4QSU'
  AND closed_at >= TIMESTAMP('2025-03-01')
ORDER BY ledger_sequence;
