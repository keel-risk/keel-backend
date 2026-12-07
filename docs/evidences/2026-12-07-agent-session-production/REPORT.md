# keel-mcp session against https://api.keels.app/v1

Recorded 2026-12-07T02:12:59.071Z with `npx -y @keel-official/mcp@0.3.0` (keel 0.3.0). Result: **PASS**.

| # | Tool | Arguments | API body | Member | Match | Tool SHA-256 | API SHA-256 |
|---|---|---|---|---|---|---|---|
| 1 | get_exposures | `{}` | 1 | exposures (the whole body) | yes | `681486d7ed9a6764` | `681486d7ed9a6764` |
| 2 | get_collapse_events | `{"assetId":"USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC"}` | 2 | collapseEvents | yes | `ca25a927d8f665e9` | `ca25a927d8f665e9` |
| 2 | get_collapse_events | `{"assetId":"USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC"}` | 2 | collapseRule | yes | `b8e9cbb20bf26bbd` | `b8e9cbb20bf26bbd` |
| 3 | get_band_transitions | `{"asset":"USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC"}` | 3 | events (26 tool, 26 feed) | yes | `ac5ec45d349d21c4` | `ac5ec45d349d21c4` |
| 4 | get_band_transitions | `{}` | 4 | events (200 tool, 200 feed) | yes | `ca3728dfcbbdb12e` | `ca3728dfcbbdb12e` |

API bodies (`api/NN.body`, verbatim):

| # | Path | Status | Methodology | Bytes | SHA-256 |
|---|---|---|---|---|---|
| 1 | `/exposures` | 200 | 1.0.8-draft | 26141 | `957642b6ea7aed03466c58455e820668145478edb1cbc95df6cdbef3f220a487` |
| 2 | `/asset/USTRY%3AGCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC/history?resolution=day&limit=2000` | 200 | 1.0.8-draft | 1157486 | `a73d1443806074230ce8ed28d1ea6480cdda2f3edcf55931a01903b9c22d73d5` |
| 3 | `/feed.atom?asset=USTRY%3AGCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC` | 200 | 1.0.8-draft | 46640 | `083e85b51861b203617d2d5d54c8cb00d3f02cd403622fa55e492871685c765f` |
| 4 | `/feed.atom` | 200 | 1.0.8-draft | 319485 | `5d2d8ec3f66504340af7ea17e18ddd3f61ec44f6b64ef1e77fd20d6786a4c630` |
