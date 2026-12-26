# Platform acceptance

| Capability | Desktop | Headless | iOS | Android |
|---|---|---|---|---|
| Workspace and density | Headless UI tests | N/A | SwiftUI source | Compose source |
| Theme and language | System/manual, EN/中文 | N/A | System | System |
| Persistent preferences | JSON | N/A | In memory | In memory |
| Health and lifecycle | Independent | GET /health | N/A | N/A |
| SendKey → RowKey | Contract | Contract | XCTest source | JUnit source |
| Live Activity | N/A | N/A | Attributes only | N/A |
| Remote sync | Planned | Planned | Planned | Planned |

## Copy for each change

| Scenario and expected result | Desktop | Headless | iOS | Android |
|---|---|---|---|---|
| Happy path | Pending | Pending | Pending | Pending |
| Offline, retry, duplicate and reset | Pending | Pending | Pending | Pending |
| Upgrade and restart | Pending | Pending | Pending | Pending |

- [ ] Specify contract revision, target versions, device/OS and evidence for each cell. Explain N/A and assign an owner for gaps.
- [ ] Verify both appearances and languages, long text, assistive names, focus, keyboard or touch, reduced motion and cancellation.
- [ ] Record exact commands and distinguish source review, headless execution, device acceptance and deployment.
