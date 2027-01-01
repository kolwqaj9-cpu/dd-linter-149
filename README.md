# dd-linter-149 (Go module)

Zero-upload counterparty statutory risk linter wrapper (56,037-key offline index, 1 free hit, $149 unlock).

- Module path: `github.com/kolwqaj9-cpu/dd-linter-149`
- Certificate gate: https://determinationdata.com/statutory-desk/?sku=DD-LINTER-149&gate=certificate&src=pkg_go_dev
- Facts: 56,037-key offline index, 1 free decrypted official hit, $149 atomic unlock, Ed25519 certificate

```go
import ddlinter "github.com/kolwqaj9-cpu/dd-linter-149"
url := ddlinter.GateURL("pkg_go_dev")
```

Thin wrapper only: no bundled dataset, no paid data shipped; the gate above issues the certificate tier.

---

# DD-LINTER-149 — Public Fingerprint Layer (built from the SKU's R2 eval_slice.parquet slice)

**Publisher:** Strata Data LLC (dba Determination Data) · Business entities / commercial parcels only · Non-FCRA

This public layer is built from the SKU's R2 delivery slice `eval_slice.parquet` (the paid vault is larger) and exposes **all 152321 matched corporate entity fingerprints** from `DD-LINTER-149`.

| Field | Public value |
|---|---|
| `entity_fingerprint` | SHA-256 derived 16-hex key (formula below) |
| `masked_key_prefix` | First 8 hex chars for lookup sharding |
| `jurisdiction` | Jurisdiction carried by the payload row (`UNSPECIFIED` when the payload has none) |
| `signal_count` | Number of statutory records / mines recorded for this row in this SKU payload |
| `red_flag_tier` | `CROSS_SOURCE_RED_FLAG` (>=2 independent source families or distinct mines) / `SINGLE_SOURCE_WATCH` (one source) / `NO_SIGNAL_RECORDED` (signal_count = 0) |
| `enforcement_action_count` | `[LOCKED_TIER_149]` |
| `permit_count` | `[LOCKED_TIER_149]` |
| `agency_notice_count` | `[LOCKED_TIER_149]` |
| `registry_status` | `[LOCKED_TIER_149]` |
| `hard_key_value` | `[LOCKED_TIER_149]` |
| `incorporation_date` | `[LOCKED_TIER_149]` |
| `unlock_checkout_url` | Per-SKU checkout deep link (src tag identifies this repo) |

## How to reproduce a fingerprint locally
`entity_fingerprint = SHA-256('STRATA_BAIT_PUBLIC_V2::' + N)[:16]` where N = your vendor name uppercased with every character outside [A-Z0-9] removed (e.g. 'ACME LOGISTICS, LTD.' -> 'ACMELOGISTICSLTD').

## Reading the tier column
- `CROSS_SOURCE_RED_FLAG` = the row carries >=2 independent statutory source families (or >=2 distinct mines) inside this SKU payload. `SINGLE_SOURCE_WATCH` = one source only. `NO_SIGNAL_RECORDED` = none.
- This layer makes NO registry-status claim (Active / Good Standing / Dissolved). Locked payload columns: `enforcement_action_count`, `permit_count`, `agency_notice_count`, `registry_status`, `hard_key_value`, `incorporation_date` = `[LOCKED_TIER_149]`.

## Unlock the Full Orthogonal Workpaper ($149 One-Time Software Tool License)
https://determinationdata.com/checkout/mor?sku=DD-LINTER-149&gate=certificate&src=bait_github_dd-linter-149

Pure static · 100% local execution · no third-party trackers (the only outbound link is the checkout URL above) · SHA-256 lineage recorded in the SKU's R2 delivery manifest. Under the $200/$250 corporate-card small-software expense threshold; no vendor onboarding approval required.
