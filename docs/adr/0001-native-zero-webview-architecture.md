# ADR-0001 · Native clients and portable core

Accepted · 2026-12-26

## Context
Each platform needs local interaction, predictable packaging and independently testable state. The service must run on a machine without a display.

## Decision
Use CGO-disabled Go with MyGo native GPU content on desktop, SwiftUI on iOS and Compose on Android. Keep the daemon independent of graphics. Exchange versioned state through explicit adapters when synchronization is introduced. Exclude embedded web runtimes and Node services.

## Consequences
Each platform owns rendering, accessibility and signing. Maintain parity through token tables, common state invariants and separate acceptance evidence. Optional dynamic libraries require packaging review.

## Verification
Run the import fence, native headless tests and target matrix. Require a superseding ADR for any runtime change.
