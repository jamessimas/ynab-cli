# ynab-cli tasks

33 tasks in 10 phases. Hand each agent `DESIGN.md` plus one task file. One task = one PR.

Tasks whose dependencies are all merged can run in parallel. The daily clearing loop is usable after phase 6.


## Phase 0: Scaffolding

| Task | Depends on |
| --- | --- |
| [0.1 Repo skeleton](0-1-repo-skeleton.md) | none |
| [0.2 CI workflow](0-2-ci-workflow.md) | 0.1 |
| [0.3 money package](0-3-money-package.md) | 0.1 |

## Phase 1: Config and paths

| Task | Depends on |
| --- | --- |
| [1.1 paths package](1-1-paths-package.md) | 0.1 |
| [1.2 config package](1-2-config-package.md) | 1.1 |
| [1.3 state package](1-3-state-package.md) | 1.1 |

## Phase 2: YNAB client

| Task | Depends on |
| --- | --- |
| [2.1 YNAB HTTP core](2-1-ynab-http-core.md) | 0.1 |
| [2.2 YNAB types and reads](2-2-ynab-types-and-reads.md) | 2.1 |
| [2.3 YNAB transaction writes](2-3-ynab-transaction-writes.md) | 2.2 |

## Phase 3: Store and cache

| Task | Depends on |
| --- | --- |
| [3.1 store: build and balances](3-1-store-build-and-balances.md) | 2.2, 0.3 |
| [3.2 store: delta merge](3-2-store-delta-merge.md) | 3.1 |
| [3.3 store: cache file](3-3-store-cache-file.md) | 3.2, 1.1, 1.3 |

## Phase 4: Staging and sync

| Task | Depends on |
| --- | --- |
| [4.1 stage: op log, overlay and undo](4-1-stage-op-log-overlay-and-undo.md) | 3.1 |
| [4.2 stage: squash and persist](4-2-stage-squash-and-persist.md) | 4.1, 1.3 |
| [4.3 sync engine](4-3-sync-engine.md) | 4.2, 3.3, 2.3 |

## Phase 5: TUI shell

| Task | Depends on |
| --- | --- |
| [5.1 UI root model](5-1-ui-root-model.md) | 0.1 |
| [5.2 Startup flow](5-2-startup-flow.md) | 5.1, 4.3, 1.2 |
| [5.3 Accounts pane](5-3-accounts-pane.md) | 5.2 |

## Phase 6: Register (daily loop)

| Task | Depends on |
| --- | --- |
| [6.1 Register: read-only grid](6-1-register-read-only-grid.md) | 5.3 |
| [6.2 Register: row actions and sync keys](6-2-register-row-actions-and-sync-keys.md) | 6.1, 4.3 |
| [6.3 Register: multi-select](6-3-register-multi-select.md) | 6.2 |
| [6.4 Register: inline editing](6-4-register-inline-editing.md) | 6.2 |
| [6.5 Fuzzy matcher and picker](6-5-fuzzy-matcher-and-picker.md) | 6.4 |
| [6.6 Add transaction](6-6-add-transaction.md) | 6.5 |
| [6.7 Filter and outstanding](6-7-filter-and-outstanding.md) | 6.1 |

## Phase 7: Splits and reconcile

| Task | Depends on |
| --- | --- |
| [7.1 Show splits](7-1-show-splits.md) | 6.1 |
| [7.2 Create a split](7-2-create-a-split.md) | 7.1, 6.5 |
| [7.3 Existing splits: limited edits](7-3-existing-splits-limited-edits.md) | 7.2 |
| [7.4 Reconcile](7-4-reconcile.md) | 6.2 |

## Phase 8: Plan view

| Task | Depends on |
| --- | --- |
| [8.1 Plan view (read-only)](8-1-plan-view-read-only.md) | 5.2 |

## Phase 9: Integration and release

| Task | Depends on |
| --- | --- |
| [9.1 Integration suite](9-1-integration-suite.md) | 6.6, 7.4 |
| [9.2 Live smoke test](9-2-live-smoke-test.md) | 9.1 |
| [9.3 Release workflow and README](9-3-release-workflow-and-readme.md) | 9.1 |

## Suggested parallel waves

1. 0.1
2. 0.2, 0.3, 1.1, 2.1, 5.1
3. 1.2, 1.3, 2.2
4. 2.3, 3.1
5. 3.2, 4.1
6. 3.3, 4.2
7. 4.3
8. 5.2
9. 5.3, 8.1
10. 6.1
11. 6.2, 6.7, 7.1
12. 6.3, 6.4, 7.4
13. 6.5
14. 6.6, 7.2
15. 7.3, 9.1
16. 9.2, 9.3
