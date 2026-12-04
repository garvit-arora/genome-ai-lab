# Scientific document ingestion

- PDFs are untrusted bytes. Parse only within documented size/page/text bounds; never execute attachments, scripts or downloaded code. Preserve original bytes and SHA-256 before considering an optimized derivative.
- A source span is an observation of extracted text, not a verified claim. Keep page, character offsets, page text hash, document hash, extractor version and exact catalog version link. Do not derive scientific truth from lexical rank.
- Mongo stores bounded text/provenance and archive IDs, not PDF binaries. Drive is the byte archive. A failed or uncertain archive must not produce a successful Mongo document record.
- Changes to normalization or segmentation require a new extractor version; retain older records for audit and constrain default searches to the current version. Keep idempotency and version-link conflicts explicit.
- Before model use, compile bounded context with the Scientific Context Compiler and label source text untrusted. Graph projection, claim extraction and independent verification are separate gates.
