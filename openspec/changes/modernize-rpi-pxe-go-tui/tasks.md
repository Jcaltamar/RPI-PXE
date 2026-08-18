# Implementation Tasks: Modernize RPi-PXE with a Safe Go TUI

## Review Workload Forecast

| Field | Value |
| ------- | ------- |
| Estimated changed lines | 900–1,400 authored lines across Slice 0 and later operational slices; Slice 0 should be split into approximately 3 reviewable units of 180–350 lines each |
| 400-line budget risk | High |
| Chained PRs recommended | Yes |
| Suggested split | Slice 0A foundation → Slice 0B safety policies and dry-run → Slice 0C inventory/TUI → Slice 1 discovery and image intake → Slice 2 server configuration → Slice 3 deployment → Slice 4 backup/restore → Slice 5 observability/lifecycle |
| Delivery strategy | ask-on-risk |
| Chain strategy | pending |

Decision needed before apply: Yes
Chained PRs recommended: Yes
Chain strategy: pending
400-line budget risk: High

The repository is not a Git repository. Do not create branch, commit, or PR tasks until Git is explicitly initialized. Each work unit still requires a focused verification result, runtime-harness result or explicit `N/A`, and an independent rollback boundary.

## Delivery and Dependency Rules

- Execute Slice 0 first; no operational adapter may be enabled by these tasks.
- Every implementation unit follows **RED → GREEN → TRIANGULATE → REFACTOR**. Use `go test ./...` after `go.mod` and packages exist; run the narrow package test first when possible.
- Keep tests, implementation, deterministic fixtures, and directly relevant documentation in the same work unit.
- Use `t.TempDir()` for filesystem tests, table-driven scenario tests, fakes for external effects, direct `Model.Update()` tests for TUI transitions, and explicit golden update/re-run procedures.
- Preserve `RPi-PXE.sh` unchanged. Legacy state is inventory evidence only and is never imported, overwritten, deleted, or used as rollback.
- Compatibility support is fail-closed. Pi 4/Pi 5, current Raspberry Pi OS arm64, firmware/EEPROM, boot protocol/assets, NFS behavior, GPIO, and backup/restore evidence must be represented explicitly; no model detection or apparent command success may enable deployment.

## Slice 0A — Executable and Architectural Foundation

**Dependency:** none. **Finish when:** a buildable module and composition root exist, domain/application boundaries compile, and all declared external effects are behind ports. **Rollback:** remove only the new Go module and Slice 0A files; leave `RPi-PXE.sh` and host state untouched.

### RED

- [x] **0A.1** Add `go.mod` with the selected Go version and Bubble Tea dependency, then add initial failing package-boundary/build tests under `internal/domain/`, `internal/application/`, and `cmd/rpi-pxe/` proving the intended dependency direction and executable entry point.
- [x] **0A.2** Add failing table-driven domain tests for validated IDs, device/deployment identity, image facts, plans/effects, manifests, backup metadata, compatibility evidence, typed errors, and the `NewDeployment` versus `IdentityPreservingRestore` distinction.

### GREEN

- [x] **0A.3** Implement `cmd/rpi-pxe/main.go` as the composition root with process-signal/context handling and explicit inventory/dry-run mode selection; do not compose mutation adapters.
- [x] **0A.4** Implement the initial value objects and enums in `internal/domain/identity.go`, `image.go`, `deployment.go`, `plan.go`, `manifest.go`, `backup.go`, `compatibility.go`, and `errors.go` with validation that rejects unknown major schemas, invalid enums, and malformed identifiers.
- [x] **0A.5** Define `internal/application/ports.go` for `HostFacts`, `Storage`, `PrivilegedHost`, `RemoteInspector`, `ImageIntake`, `OperationJournal`, `ManifestRepository`, `CompatibilityCatalog`, `Clock`, and `IDSource`; define `internal/application/service.go` for the narrow inbound use-case contract.
- [x] **0A.6** Add `internal/testkit/` fakes/builders for facts, storage, privileged planning, journals, clocks, IDs, and compatibility catalogs. Fakes must record typed calls rather than command strings and must expose mutation-call counts.

### TRIANGULATE

- [x] **0A.7** Run focused domain/application tests, `go test ./...`, `go vet ./...`, and `gofmt`; verify domain imports do not include Bubble Tea, Linux, command, SSH, or adapter packages and that the composition root builds without operational capabilities.

### REFACTOR

- [x] **0A.8** Refactor package names, constructors, error wrapping, and test builders for one-way dependencies and readable scenario names; update `design.md` only if the implemented Slice 0 boundary materially differs from the approved design.

## Slice 0B — Safety Policies, Canonical Plans, and Non-Mutating Dry Run

**Dependency:** Slice 0A. **Finish when:** safety policies produce deterministic plans and inventory/dry-run proves zero host mutation. **Rollback:** remove Slice 0B policy, serialization, storage-validation, and dry-run files without affecting Slice 0A types/ports.

### RED

- [x] **0B.1** Add failing tests in `internal/domain/*_test.go` for path traversal, symlink escape, device-node/unmounted storage rejection, ownership/capacity/containment checks, identity/IP conflicts from active/reservation/discovery/restore records, incomplete compatibility evidence, and legacy coexistence reporting for `/PXE`, `/NFSPXE`, directory images, `RPi-PXE.conf`, Samba/NAS, and exports.
- [x] **0B.2** Add failing canonicalization tests for `internal/domain/plan.go` and `manifest.go`: reordered sets yield identical JSON and SHA-256 digest; timestamps are excluded from content IDs; secret-bearing fields cannot serialize; unsupported schema versions fail closed.
- [x] **0B.3** Add failing tests for `internal/application/inventory.go` and a planning-only privileged recorder proving approved typed effects are described but never executed, shell-shaped input/unapproved executable/unrestricted sudo is rejected, cancellation is safe, and dry-run records zero mutation calls.
- [x] **0B.4** Add failing secret-lifecycle tests using a sentinel password across application requests, events, errors, plan rendering, manifests, journals, configuration, backup placeholders, and captured output; assert masked presentation and release on success, cancellation, failure, and panic-boundary cleanup.

### GREEN

- [x] **0B.5** Implement `internal/domain/plan.go`, `manifest.go`, `compatibility.go`, and conflict/path policy helpers for deterministic plans, typed effects, rollback references, fact revisions, support status (`unsupported`, `experimental`, `supported`), and fail-closed compatibility decisions.
- [x] **0B.6** Implement `internal/adapters/storage/` contained storage-root/child validation using read-only facts, `t.TempDir()`-compatible seams, symlink checks, and metadata-backed targets; never format, mount, unmount, partition, or accept a device node.
- [x] **0B.7** Implement `internal/adapters/host/` planning-only typed operation dispatch and redacted structured events; no process execution or production apply path is composed in Slice 0.
- [x] **0B.8** Implement `internal/application/inventory.go` and `internal/application/recovery.go` for read-only facts, legacy coexistence findings, unavailable-capability responses, deterministic dry-run plans, cancellation, and incomplete-operation reporting without converting interruption into success.
- [x] **0B.9** Add secret-bearing operation input and redaction/release behavior in the application boundary without putting credentials in domain state or any serializable type.
- [x] **0B.10** Add deterministic fixtures under `testdata/facts/`, `testdata/manifests/`, `testdata/compatibility/`, and `testdata/config/` covering valid, incomplete, contradictory, Pi 4, and Pi 5 experimental evidence. Document fixture provenance and explicitly mark physical evidence as absent where it is absent.

### TRIANGULATE

- [x] **0B.11** Run narrow domain, storage, and application tests, then `go test ./...`, `go vet ./...`, and `gofmt`; run golden tests with the repository-supported `-update` path only when required, inspect diffs, and rerun without `-update`.
- [x] **0B.12** Verify a dry-run against fakes produces a stable plan and zero mutation calls; verify all sentinel credentials are absent from captured artifacts; verify legacy fixtures are reported and unchanged.

### REFACTOR

- [x] **0B.13** Refactor policy composition to keep pure domain rules separate from adapter concerns, centralize redaction and canonical encoding, and document the exact Slice 0 rollback boundary and unavailable operational capabilities in the relevant package documentation.

## Slice 0C — Inventory and Dry-Run Bubble Tea Workflow

**Dependency:** Slice 0B. **Finish when:** an operator can inspect facts, validation findings, unavailable capabilities, and a deterministic dry-run preview through Bubble Tea without direct effects. **Rollback:** remove `internal/tui/` and its tests/fixtures; retain domain/application safety policies.

### RED

- [x] **0C.1** Add direct `Model.Update()` tests for `internal/tui/model.go`, `inventory.go`, `forms.go`, `secrets.go`, and `preview.go` covering inventory, validation findings, masked secrets, preview, explicit confirmation boundary, cancellation, unavailable capability, error, and interrupted-operation states.
- [x] **0C.2** Add a focused test proving TUI handlers call only the inbound application service and cannot access command, filesystem, SSH, or host-mutation adapters; use `teatest` only for an essential end-to-end interaction not covered by `Model.Update()` tests.

### GREEN

- [x] **0C.3** Implement the minimal Bubble Tea model/state machine and typed form state for inventory and dry-run only. Render plain-language effects, risks, affected resources, rollback/unavailable reasons, and masked credential fields.
- [x] **0C.4** Wire `cmd/rpi-pxe` to the TUI/application composition root with cancellation and signal handling; ensure no confirmation path invokes mutation and no credential is persisted.
- [x] **0C.5** Add deterministic TUI golden fixtures under `testdata/config/` or a dedicated `testdata/tui/` directory only if rendered output is golden-tested; document the explicit `-update` and inspection procedure.

### TRIANGULATE

- [x] **0C.6** Run focused TUI tests, `go test ./...`, `go vet ./...`, and `gofmt`; manually run the non-mutating executable workflow and record the runtime harness result as `N/A` for host mutation because Slice 0 intentionally has no mutation adapter.
- [x] **0C.7** Verify the final Slice 0 acceptance scenarios: inventory/dry-run changes no packages, services, network, storage, images, deployments, or credentials; unsupported operational capability is clearly unavailable; legacy state is only reported.

### REFACTOR

- [x] **0C.8** Refactor TUI rendering and state transitions to keep product language separate from policy, remove duplicated validation formatting, and update `design.md`/Slice 0 documentation only for verified implementation facts.

## Compatibility Evidence Workstream — Required Gate Before Operational Enablement

**Dependency:** may begin in parallel with Slice 0, but it gates Slices 1–5. **Finish when:** each proposed matrix entry has complete evidence or remains explicitly experimental/unsupported. **Rollback:** remove only unapproved catalog entries/evidence records; never change deployment policy to infer support.

- [x] **C.1** Choose and record exact candidate environments in `testdata/compatibility/` and documentation: Raspberry Pi 4 variants, Raspberry Pi 5 variants, current 64-bit Raspberry Pi OS release(s), arm64 architecture, EEPROM/firmware versions, boot assets/protocol, boot partition/layout, kernel/initramfs/cmdline/mount behavior, and NFS protocol/version. Unresolved choices remain gated decisions.
- [x] **C.2** Add deterministic parser/renderer fixture tests for each candidate profile, including dnsmasq ProxyDHCP/TFTP, NFS exports, client boot configuration, and GPIO-relevant overlays/packages/permissions/services. Do not encode unverified Pi 5/current OS behavior as constants.
- [x] **C.3** Define the evidence record schema and review checklist with authoritative upstream prerequisite references, tool/version, exact environment identity, artifact digest/reference, result, timestamp, approval metadata, and no credentials/private raw logs.
- [ ] **C.4** Run exact-environment integration evidence for each enabled candidate: generated configuration validation, cold network boot, post-boot health, observable GPIO acceptance, NFS behavior, live-clone consistency, and backup/restore drill. Attach results to the matrix entry.
- [x] **C.5** Add automated gating tests proving any missing, contradictory, or unverifiable firmware/boot/NFS/GPIO/backup/restore evidence evaluates to `experimental` or `unsupported` and blocks deployment availability.

## Later Dependency-Gated Operational Slices

These are planning boundaries, not Slice 0 implementation tasks. Each slice must repeat RED → GREEN → TRIANGULATE → REFACTOR and include its code, tests, fixtures/docs, runtime evidence, and rollback boundary in one reviewable work unit.

- [ ] **S1 — Discovery and image intake:** add `internal/adapters/linuxfacts/`, `remote/`, `images/`, and intake/discovery use cases only after controlled transport, host-key, timeout, remote sudo, image integrity/content/architecture/OS/capacity, and clone consistency tests exist. Include bounded/cancellable probing without `eth0`, `/24`, or OUI-only assumptions.
- [ ] **S2 — Safe server configuration:** add typed package/service operations, `pxe/`, `nfs/`, `network/`, and `systemd/` renderers/validators and staged activation. Prove router DHCP remains authoritative, unrelated configuration is preserved, rollback state is captured, and failed health checks stop the transaction.
- [ ] **S3 — New-client deployment:** enable only matrix entries with complete Pi 4/Pi 5/current OS/NFS/GPIO evidence. Add conflict sources, identity policy, client/server rendering, health checks, cold-boot evidence, and GPIO acceptance evidence.
- [ ] **S4 — Backup and restore:** add verified compressed archives, five-day systemd timer, latest-two-verified retention, complete-server restore, selected-client identity-preserving restore, capacity/conflict preflight, interruption recovery, and restore drills.
- [ ] **S5 — Observability and lifecycle:** add the documented Prometheus-compatible boundary, health/metrics tests without a resident TUI, safe decommissioning, audit records, interruption diagnostics, and final operational documentation. Continuous monitoring and alerting remain outside the application.

## Apply Gate

Before starting any Slice 0 apply work, resolve the `ask-on-risk` decision because the overall change is forecast above the 400-line review budget. If approved, select a chain strategy before any Git-based delivery work; until Git is initialized, implement only the bounded work unit and record verification/rollback evidence without creating branches, commits, or PRs.
