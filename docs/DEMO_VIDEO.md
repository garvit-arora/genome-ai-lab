# 90-second submission video script

Record an actual screen share. Do not substitute generated screenshots or claim a chat answer, archive upload or scientific finding that the recording does not show.

## 0:00–0:15 — Research problem

Show the Genome AI Labs landing page.

“Research papers arrive faster than anyone can evaluate them. We are building a workspace that keeps literature connected to its sources and makes the path toward reproducible research visible.”

## 0:15–0:40 — The saved Relate graph

Show the public GitHub README and run its read-only `relate query` against `data/research-graph.rl` in a clean clone. Show real publication titles and source slugs in the CLI output.

“Relate is running here in single-file mode. This saved graph records observed publication versions and where they were found. The repository includes the file, so anyone can clone it and inspect the same relationships without an account or API key.”

## 0:40–1:05 — Working integration

Show `scientific/graph_service/store.py`, then the live News and Sources pages. If `/api/health/ready` is 200, briefly show its backend and graph component states.

“The Python service reads and writes Relate through its client. MongoDB holds the operational records, and the hosted graph is rebuilt from those records after a restart. The dashboard separates collected literature from verified scientific results.”

## 1:05–1:30 — Limits and direction

Show the dashboard’s research progress or the project’s status page.

“This is research infrastructure in progress. Source collection and graph provenance work today; isolated full-text indexing, independent experimental verification and manuscript generation remain future work. Our goal is to make each research claim traceable to evidence, not merely produce confident text.”
