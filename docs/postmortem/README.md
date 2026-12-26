# Postmortem first

Before editing, search this directory by visible symptom, state owner and API name, e.g. `rg -i 'reset|snapshot|revision' docs/postmortem`. Read the related fence and reproduce locally. If a lesson already exists, extend it with new evidence.

For a new incident copy TEMPLATE.md to NNN-short-name.md. Include a minimal bad/good example and a deterministic regression test that fails before the fix and passes afterward. Link the test and PR in the record. Reviewers must run the fence before closing. Remove credentials, identifiers and private payloads.
