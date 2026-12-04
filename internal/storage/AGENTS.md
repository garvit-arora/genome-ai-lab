# Artifact storage subsystem

- Local SHA-256 bytes are retained until a remote upload is independently downloaded and hash-verified. A Drive file ID alone is not proof of archival success.
- OAuth client secret, refresh token, access token and resumable session URL are secrets. Never print them or upstream error bodies; expose only bounded HTTP status and allowlisted OAuth error codes.
- Drive is optional and never authoritative for contracts, budgets, evidence status or scientific claims. No background upload without a configured folder and a passing read-only folder check.
- Treat uncertain upload outcomes as pending reconciliation. Do not retry by creating a new object until a hash-scoped lookup is completed. Test duplicate and corrupted-remote failure paths.
- `drive.file` may not see an existing folder unless the app created or was explicitly granted access to it. Do not widen to the full Drive scope as a silent fallback.
