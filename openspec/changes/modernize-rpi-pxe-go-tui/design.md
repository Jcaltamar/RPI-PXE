# Architecture Design: Safe Go TUI for RPi-PXE

## Decision summary

Build one local Go executable using hexagonal architecture. Bubble Tea is an inbound adapter; it submits typed requests to application use cases and renders state, but it cannot execute commands or mutate files. Domain and application packages own policy, plans, manifests, compatibility gates, conflict rules, and recovery state. Narrow outbound ports isolate local privilege, storage, SSH, image inspection, network discovery, configuration activation, backup, systemd, and Prometheus integration.

The first implementation route, **Slice 0**, is deliberately non-destructive: it establishes the module, core types, ports, deterministic planning, path and secret safety, conflict checks, compatibility evidence, and an inventory/dry-run TUI. Operational adapters attach in later slices and remain unavailable until their compatibility and rollback evidence passes.

This is a single-host application, not a distributed system. The only unattended process is a systemd timer invoking a non-interactive backup subcommand. Prometheus remains an external continuous-monitoring system.

## Design goals and constraints

| Goal | Design consequence |
| --- | --- |
| Safe for novice operators | Use cases derive technical settings, return a preview, and require a separate confirmation token before mutation. |
| Least privilege | The TUI runs unprivileged. A local privileged adapter accepts a closed set of typed operations, never arbitrary shell. |
| Strict TDD | Domain/application code depends only on small ports. Fakes and deterministic fixtures are first-class. |
| Recoverable mutation | Every operational workflow writes a durable journal, stages and validates changes, captures prior state, applies declared effects, health-checks, and either commits or rolls back. |
| Existing router remains DHCP authority | The network policy can generate ProxyDHCP/TFTP only. Full-DHCP plans fail validation. |
| Unknown hardware behavior fails closed | Pi 4/Pi 5, firmware, NFS, boot, and GPIO details are versioned compatibility data, never hard-coded guesses. |
| Secrets do not persist | Credentials are operation-scoped values supplied directly to the remote adapter and excluded from all serializable models. |
| Preserve unrelated host state | Own generated fragments and application metadata; do not replace broad system files. |
| Proportional architecture | One binary, one local metadata store, filesystem-backed journals, and direct adapters; no daemon, database, queue, or RPC service. |

## System context

```text
Operator
   |
   v
Bubble Tea adapter ----> Application use cases ----> Domain policies/models
                               |                           (no I/O)
                               |
              +----------------+-------------------------------+
              | outbound ports                                  |
              v                                                 v
  inventory/storage/network adapters              plan/manifest repository
  SSH + remote-sudo adapter                       operation journal
  image intake adapter                            compatibility catalog
  privileged host adapter
  backup/archive adapter
  systemd adapter
  Prometheus integration adapter
```

Dependency rule:

1. `internal/domain` imports only the standard library and has no knowledge of Bubble Tea, commands, SSH, Linux paths, or serialization adapters.
2. `internal/application` imports the domain and declares outbound ports. It orchestrates use cases and transactions.
3. `internal/adapters/*` implement ports and may import operating-system or third-party libraries.
4. `internal/tui` is an inbound adapter over application interfaces. No outbound adapter is exposed directly to it.
5. `cmd/rpi-pxe` is the composition root. It selects real, dry-run, or fixture adapters and owns process signal handling.

## Proposed package and file boundaries

```text
go.mod
cmd/rpi-pxe/main.go                  composition root and CLI mode selection

internal/domain/
  identity.go                        device/deployment identity and conflict keys
  image.go                           image facts and deployability state
  deployment.go                      new-deploy versus identity-preserving restore policy
  plan.go                            deterministic plans, steps, effects, risks, rollback refs
  manifest.go                        versioned manifest envelopes and digest rules
  compatibility.go                   matrix entries, evidence gates, support decision
  backup.go                          backup scope, verification, and retention policy
  errors.go                          typed validation/conflict/unsupported errors

internal/application/
  ports.go                           outbound port interfaces
  inventory.go                       non-mutating inventory use case
  plan_install.go                    later installation planner
  intake_image.go                    later clone/import orchestration
  deploy.go                          later deployment transaction
  backup.go                          later backup transaction
  restore.go                         later restore transaction
  recovery.go                        journal inspection and continuation/cleanup plans
  service.go                         narrow inbound use-case interface for TUI/CLI

internal/tui/
  model.go                           top-level state machine
  inventory.go                       inventory and dry-run screens
  forms.go                           typed form state and validation messages
  secrets.go                         masked secret field and release behavior
  preview.go                         plan/effect/rollback preview

internal/adapters/
  host/                              typed local privileged-operation dispatcher
  linuxfacts/                        interfaces, routes, mounts, services, legacy discovery
  storage/                           contained paths, staging, atomic publish, journals
  remote/                            SSH, host-key policy, remote sudo allowlist
  images/                            .img/.img.xz intake and compatibility-selected inspectors
  pxe/                               dnsmasq/TFTP and client boot configuration renderers
  nfs/                               exports renderer/validator
  network/                           reservation guidance and optional static adapter
  backup/                            deterministic archive creation and verification
  systemd/                           service/unit/timer installation and health checks
  prometheus/                        selected metrics contract adapter
  config/                            application configuration and owned fragment metadata

internal/testkit/                    reusable fakes/builders for internal package tests
testdata/                            sanitized, deterministic cross-package fixtures
```

These are intended boundaries, not a requirement to create every package in Slice 0. Slice 0 creates only packages needed by the executable foundation and dry-run inventory. Later packages are added with the capability they implement.

## Core domain model

### Plans and deterministic manifests

A `Plan` is immutable after construction and contains:

- schema version and plan kind;
- stable plan ID derived from canonical non-secret inputs and discovered-fact revisions;
- target and compatibility entry IDs;
- ordered `Step` values with stable IDs, typed effects, privilege level, preconditions, validation, rollback reference, and interruption policy;
- affected owned paths and services;
- risks, confirmation requirements, and unavailable capability reasons;
- source fact revision and expiry so stale network/inventory plans cannot be confirmed.

Domain steps describe effects such as `WriteOwnedFragment`, `PublishStage`, `ReloadService`, or `VerifyArchive`; they do not contain executable names or shell arguments. The adapter translates each supported effect to a closed typed operation.

Canonical persisted envelopes use versioned JSON with these rules:

- explicit schema version and kind;
- stable field names;
- sets normalized to sorted slices before encoding;
- timestamps supplied by a `Clock` port and omitted from content-derived IDs;
- no maps in hash-bearing payloads unless keys are canonicalized;
- SHA-256 digest over canonical payload bytes, excluding the digest field;
- unknown major schema versions rejected; unknown required fields or enum values fail closed.

Human-readable plans may be rendered from the canonical model, but rendered text is not authority for execution. Confirmation binds to plan ID and fact revision. Any changed input or refreshed fact invalidates confirmation and requires a new preview.

### Identity and conflicts

`DeviceIdentity` keeps fields distinct rather than collapsing them into a serial string:

- hardware/model identity and evidence source;
- application deployment ID;
- hostname;
- machine ID;
- SSH host-key fingerprints;
- network interface identities;
- desired/reserved addresses;
- PXE client selector required by the selected compatibility entry.

`DeploymentMode` is either `NewDeployment` or `IdentityPreservingRestore`.

- A new deployment may change only fields explicitly listed by its approved identity policy.
- A restore takes preserved fields from a verified archive; operator edits to those fields are rejected.
- `ConflictChecker` evaluates active deployment manifests, current discovery, reservation records, and restore metadata. A duplicate, stale-ambiguous, or unavailable source blocks the plan.

### Compatibility evidence

Compatibility is loaded through a `CompatibilityCatalog` port into versioned domain entries. An entry is keyed by exact model variant, OS release, architecture, firmware/EEPROM range, boot protocol/assets profile, boot layout profile, NFS profile, image/clone consistency profile, GPIO profile, and backup/restore profile.

Each production entry references evidence records for:

1. authoritative upstream prerequisites;
2. deterministic parser/renderer fixture tests;
3. dnsmasq, NFS, and client configuration validation;
4. physical integration run for the exact combination;
5. successful cold network boot and health checks;
6. the declared observable GPIO acceptance test;
7. backup and restore drill.

`SupportStatus` is `unsupported`, `experimental`, or `supported`. Only a complete, internally consistent entry with all applicable approved evidence can evaluate to `supported`. Evidence records include tool/version, environment identity, result, timestamp, artifact digest/reference, and reviewer/approval metadata; they contain no credentials or raw private logs.

The initial catalog contains no invented Pi 5/GPIO/NFS production entry. Unknown physical details remain data entries with missing gates and therefore block operational deployment. Adding evidence changes catalog data and fixtures, not domain control flow.

### Typed privileged operations

The application port accepts a closed operation value, not `(command, args)`:

```go
// Illustrative contract, not implementation.
type PrivilegedOperation interface { privilegedOperation() }

type InstallPackages struct { Packages []PackageName }
type WriteOwnedFragment struct { Target OwnedSystemPath; ContentDigest Digest; Mode FileMode }
type ValidateDnsmasq struct { Stage StageRef }
type ReloadService struct { Service ManagedService }
type ReloadExports struct { Fragment OwnedSystemPath }
type InstallSystemdUnit struct { Unit OwnedUnitRef }
```

Concrete types validate their own enums and value objects before reaching the adapter. The production adapter uses an explicit type switch and fixed executable/argument templates. Unknown variants, unsupported arguments, user-provided executable names, shell metacharacters, and unrestricted sudo are rejected before process creation. Commands are executed without a shell, with a minimal environment, bounded output, cancellation, and redacted structured events.

Privileged operations are split into `Plan` and `Apply` APIs. Slice 0 wires only the planning recorder; no production apply adapter is composed.

## Application ports

| Port | Responsibility | Safety contract |
| --- | --- | --- |
| `HostFacts` | Read interfaces, routes, mounts, capacity, services, legacy roots, and owned state. | Read-only, bounded, cancellable; facts carry revision/provenance. |
| `Storage` | Resolve contained relative paths, stage data, publish atomically, read owned metadata. | Never accepts devices or mount/format operations; no caller-supplied absolute child path. |
| `PrivilegedHost` | Plan/apply typed local operations and health checks. | Closed allowlist; no shell; redacted events; apply requires confirmed current plan. |
| `RemoteInspector` | Authenticate and inspect a candidate Pi. | Host-key policy, timeout, fixed read-only operations, minimal returned facts. |
| `RemoteCapture` | Produce a staged clone stream under remote sudo. | Fixed sudo operations; secrets via protected input channel; consistency policy required. |
| `ImageIntake` | Inspect/decompress/read supported image content and stage artifacts. | Read-only source, bounded decompression, no disk format/mount, incomplete stages non-deployable. |
| `ConfigRenderer` | Render owned dnsmasq/NFS/client/systemd/network fragments. | Pure deterministic output from typed facts and compatibility profile. |
| `ConfigValidator` | Validate staged generated configuration. | Runs only fixed validators against a stage; cannot activate. |
| `OperationJournal` | Persist transitions, rollback refs, and recovery instructions. | Atomic append/replace semantics; secret-free; monotonic state machine. |
| `ManifestRepository` | Read/write versioned image, deployment, backup, and ownership manifests. | Canonical encoding, digest verification, schema checks. |
| `CompatibilityCatalog` | Return versioned compatibility entries/evidence. | Invalid, contradictory, or incomplete records fail closed. |
| `ArchiveStore` | Create, verify, list, export, and retire local archives. | Verification precedes eligibility; retention never deletes known-good archives due to a failed candidate. |
| `Clock` / `IDSource` | Supply controlled time and operation IDs. | Faked in tests; content IDs remain deterministic. |
| `MetricsBoundary` | Render/validate a configured Prometheus integration. | No monitoring loop in the TUI; unavailable without a selected supported contract. |

Ports are defined from application needs, not as wrappers around entire third-party libraries.

## Secret lifecycle

Credentials are inbound operation parameters, not domain state and not serializable configuration.

1. The Bubble Tea secret field renders only a mask and does not expose the value through `String`, logging, or plan rendering.
2. On submission, ownership moves to an operation-scoped `Secret`/credential provider. The use case passes only that provider to the remote adapter.
3. Passwords are not placed in command arguments, environment variables, generated scripts, manifests, journals, telemetry, backups, or errors. The SSH implementation should use a Go SSH transport or protected standard input rather than tools that require password argv.
4. Remote sudo receives a fixed command and credential through a dedicated protected input channel; it never receives a caller-built script.
5. Completion, cancellation, panic recovery at the composition boundary, or failure calls `Destroy`, overwriting mutable buffers on a best-effort basis and dropping references.
6. Redaction occurs structurally: secret-bearing types do not implement text marshaling, and event/log fields accept only approved non-secret value types. A final defensive redactor covers adapter output.

Go cannot guarantee physical memory zeroization because of copying, runtime allocation, and OS behavior. The enforceable contract is minimum lifetime, minimum copies, no persistence or emission, no secret-bearing temporary files, and best-effort clearing.

## Storage and path safety

`StorageRoot` is created only after `HostFacts` proves that a configured directory:

- is an existing local directory on an already-mounted filesystem;
- is not a device node, symlink escape, mount request, or network share for phase one;
- has approved owner/mode and writable/capacity facts;
- does not overlap discovered legacy or system roots unless a future migration policy authorizes it.

Children are opaque validated names resolved by the storage adapter from relative components. Resolution performs clean/join, containment, symlink traversal checks, and open-time checks to reduce time-of-check/time-of-use escape. Destructive APIs accept metadata-backed IDs and an ownership manifest, never a free-form path.

Proposed owned layout beneath the configured root:

```text
.rpi-pxe/
  manifests/{images,deployments,backups}/
  operations/<operation-id>/journal.json
  compatibility/catalog.json
staging/<operation-id>/
images/<image-id>/
clients/<deployment-id>/{boot,root}/
backups/<backup-id>.archive
```

The exact archive format and image-inspection driver are adapter/configuration choices gated by compatibility evidence. Partial stages retain an `incomplete` journal state and are never listed as deployable or verified.

## Configuration ownership

The application owns only files it creates and records in an ownership manifest. Preferred host integration uses dedicated fragments:

- `/etc/rpi-pxe/config.yaml` for non-secret operator configuration;
- `/etc/dnsmasq.d/rpi-pxe.conf` for ProxyDHCP/TFTP;
- `/etc/exports.d/rpi-pxe.exports` for NFS exports;
- `rpi-pxe-backup.service` and `.timer` for unattended backup;
- application-selected network drop-ins only when an advanced static fallback adapter is explicitly enabled.

The exact supported paths are adapter policy, not user input. Before replacing an owned fragment, the transaction verifies its recorded digest; external edits cause a conflict instead of overwrite. Broad files such as `/etc/dnsmasq.conf`, `/etc/exports`, and `/etc/fstab` are inspected for conflicts but not wholesale replaced. Legacy `/PXE`, `/NFSPXE`, `RPi-PXE.conf`, Samba/NAS settings, and unmanaged exports are reported and left untouched.

Configuration precedence is: explicit CLI path to a non-secret app config, then the standard app config; environment variables are not used for passwords. Persisted configuration owns storage root, selected interface/profile IDs, compatibility catalog location, and adapter feature flags. Discovered facts and derived plans are not silently written back as operator configuration.

## Operational transaction and interruption recovery

Every later mutating use case follows one state machine:

```text
planned -> confirmed -> staging -> validated -> applying -> health-checking -> committed
                         |             |          |              |
                         +-----------> failed/rollback-required <-+
                                                    |
                                           rolled-back | recovery-required
```

Before the first mutation, the journal contains the immutable confirmed plan, previous-state digests/copies, service state, rollback steps, and an independent recovery route for network-affecting work. Each transition is persisted atomically before the corresponding side effect. Steps are idempotent or carry an explicit probe that determines whether they completed.

On startup or inventory, `RecoveryService` finds non-terminal owned journals, compares recorded and actual state through ports, and returns exactly one of:

- safe resume from the next verified step;
- bounded rollback;
- safe cleanup of an unpublished stage;
- manual recovery required with exact affected owned resources.

It never guesses that an interrupted step succeeded and never treats partial image, deployment, or archive state as valid. A failed health check stops later steps.

## Adapter attachment by slice

| Slice | New adapters | Domain/application impact |
| --- | --- | --- |
| 0: safety foundation | Read-only Linux facts, contained local storage validation, manifest/journal repository, dry-run recorder, Bubble Tea inventory shell. | Establish models, policies, ports, and unavailable-capability responses. No mutation adapter. |
| 1: discovery/image intake | Bounded LAN discovery, SSH inspection, remote capture, `.img`/`.img.xz` inspector/decompressor. | Add use-case orchestration against existing ports; image facts remain domain values. |
| 2: server configuration | Package/service dispatcher, dnsmasq/NFS/systemd renderers and validators, owned-fragment activator. | Existing plan/transaction policies orchestrate apply and rollback. |
| 3: deployment | Compatibility-selected boot/client renderer, conflict sources, deployment publisher. | Add supported deployment use case; hardware details stay catalog/profile data. |
| 4: backup/restore | Archive adapter, timer unit adapter, complete-server and selected-client restorers. | Reuse manifest, identity, transaction, retention, and compatibility policies. |
| 5: observability/lifecycle | Selected Prometheus integration and operational diagnostics. | Metrics contract port only; no TUI monitoring loop. |

Adapters never add Pi-version conditionals to domain use cases. They register support for named compatibility profiles, and the catalog selects them only when evidence is complete.

## Key sequences

### Installation and safe server configuration

```mermaid
sequenceDiagram
    actor O as Operator
    participant T as Bubble Tea adapter
    participant A as Install use case
    participant F as HostFacts
    participant C as CompatibilityCatalog
    participant R as ConfigRenderer/Validator
    participant J as OperationJournal
    participant P as PrivilegedHost

    O->>T: Select server preparation
    T->>A: PrepareInstall(typed inputs)
    A->>F: Read facts, mounts, services, conflicts
    A->>C: Resolve selected compatibility profile
    C-->>A: Supported entry or blocked reason
    A->>R: Render and validate staged owned fragments
    R-->>A: Digests and validation evidence
    A-->>T: Deterministic plan + rollback summary
    T-->>O: Preview effects and risks
    O->>T: Confirm plan ID
    T->>A: Apply(plan ID, fact revision)
    A->>J: Persist confirmed plan and previous state
    A->>P: Apply typed package/fragment/service operations
    P-->>A: Per-step results
    A->>P: Run fixed health checks
    alt all checks pass
        A->>J: Mark committed
        A-->>T: Installation result
    else apply or health check fails
        A->>J: Mark rollback-required
        A->>P: Execute bounded typed rollback
        A->>J: Mark rolled-back or recovery-required
        A-->>T: Failure and recovery route
    end
```

Slice 0 executes only through plan preview; `Apply` reports unavailable because no mutation adapter is composed.

### Clone or import deployment

```mermaid
sequenceDiagram
    actor O as Operator
    participant T as Bubble Tea adapter
    participant A as Intake/Deploy use cases
    participant S as Secret provider
    participant I as ImageIntake or RemoteCapture
    participant C as CompatibilityCatalog
    participant X as ConflictChecker
    participant R as ConfigRenderer
    participant J as OperationJournal
    participant H as PrivilegedHost/Storage

    O->>T: Choose clone or .img/.img.xz and deployment inputs
    T->>A: PrepareIntake(typed source)
    alt remote clone
        T->>S: Transfer operation-scoped credentials
        A->>I: Inspect and capture with host-key, timeout, consistency policy
        I->>S: Read credentials through protected channel
        I-->>A: Staged source facts and checksum
        S->>S: Destroy on completion/cancel/failure
    else local import
        A->>I: Inspect/decompress read-only source into bounded stage
        I-->>A: Partition/content facts and checksum
    end
    A->>C: Evaluate exact target/source compatibility evidence
    C-->>A: Supported or fail-closed reason
    A->>X: Check identity, address, reservation, active deployment conflicts
    X-->>A: Clear or conflict
    A->>R: Render client/PXE/NFS configuration from selected profiles
    A-->>T: Deployment plan, evidence, and rollback summary
    T-->>O: Preview and final confirmation
    O->>T: Confirm current plan ID
    T->>A: Apply deployment
    A->>J: Persist journal and prior state
    A->>H: Publish stage and apply typed owned configuration
    A->>H: Validate service/client health and declared GPIO evidence
    alt verified
        A->>J: Commit deployment manifest
    else interrupted or failed
        A->>J: Mark incomplete and rollback/recovery state
        A->>H: Bounded rollback where proven safe
    end
```

An imported extension alone, an inconsistent live clone, or missing physical Pi/NFS/GPIO evidence cannot produce a deployable image.

### Backup

```mermaid
sequenceDiagram
    participant D as systemd timer or TUI
    participant A as Backup use case
    participant M as ManifestRepository
    participant J as OperationJournal
    participant B as ArchiveStore

    D->>A: CreateBackup(scope, scheduled/manual)
    A->>M: Resolve owned server, image, PXE, and client manifests
    A->>J: Persist backup plan and consistency policy
    A->>B: Create deterministic compressed candidate
    B-->>A: Candidate archive, manifest, checksums
    A->>B: Re-open and verify schema, scope, bytes, checksums
    alt verification passes
        A->>M: Record verified backup manifest
        A->>B: Retain latest two verified; retire only older eligible verified archives
        A->>J: Mark committed
    else verification fails or interruption occurs
        A->>J: Mark candidate unverified/incomplete
        Note over A,B: No known-good archive is removed
    end
```

The timer invokes `rpi-pxe backup run --scheduled` every five days. It does not launch Bubble Tea. Timer installation and archive format remain disabled until their adapter and compatibility evidence are selected and tested.

### Complete-server or selected-client restore

```mermaid
sequenceDiagram
    actor O as Operator
    participant T as Bubble Tea adapter
    participant A as Restore use case
    participant B as ArchiveStore
    participant C as CompatibilityCatalog
    participant X as ConflictChecker
    participant J as OperationJournal
    participant H as PrivilegedHost/Storage

    O->>T: Select verified archive and restore scope
    T->>A: PrepareRestore(scope, target)
    A->>B: Verify archive, manifest, checksums, capacity, consistency
    A->>C: Validate archived and target compatibility evidence
    A->>X: Check preserved identity/network state and target ambiguity
    alt any check unknown, conflicting, or unsupported
        A-->>T: Blocked preflight; no mutation
    else preflight succeeds
        A-->>T: Exact restore plan and rollback summary
        T-->>O: Preview preserved identity and affected resources
        O->>T: Confirm current plan ID
        T->>A: Apply restore
        A->>J: Persist prior state and recovery route
        A->>H: Stage and atomically apply declared restore scope
        A->>H: Run service, client, boot, and applicable GPIO checks
        alt health passes
            A->>J: Mark committed
        else failure/interruption
            A->>J: Mark rollback-required
            A->>H: Bounded rollback
            A->>J: Mark rolled-back or manual recovery required
        end
    end
```

## Slice 0 concrete deliverable

Slice 0 should create only the following executable behavior:

1. Initialize the Go module and composition root.
2. Define domain value objects for IDs, identity, images, deployments, plans, effects, manifests, backups, and compatibility evidence.
3. Define application ports and inventory/dry-run use cases.
4. Implement deterministic plan/manifest encoding, typed validation errors, compatibility gating, identity/IP conflict policy, and capability-unavailable responses.
5. Implement safe storage-root and child-path validation against a fake/read-only facts boundary; no creation of operational image/client/backup content.
6. Implement secret-bearing UI input with structural non-serialization and explicit release behavior, while keeping credentialed execution unavailable.
7. Implement a planning-only privileged-operation recorder that rejects unsupported operations and records zero effects.
8. Implement read-only inventory for interfaces, mounts, capacity, service presence, and legacy coexistence. If Linux facts are not yet trustworthy, a fixture adapter is acceptable for the first RED/GREEN cycle; no mutation is introduced to compensate.
9. Provide Bubble Tea screens for inventory, unavailable capabilities, validation findings, and deterministic dry-run preview.
10. Handle cancellation and process signals without persisting credentials or converting an incomplete operation into success.

Slice 0 explicitly excludes package installation, configuration activation, SSH execution, image decompression/extraction, deployment publication, systemd timer installation, archive creation, restore, and Prometheus configuration.

## Strict-TDD seams and fixture strategy

Implementation follows RED, GREEN, TRIANGULATE, REFACTOR. Each behavior starts at the smallest public boundary that proves policy.

| Behavior | Test seam |
| --- | --- |
| Value validation, compatibility gates, retention, conflicts | Table-driven domain tests with scenario-named `t.Run` cases. |
| Plan/manifest determinism | Fixed clock/ID, reordered input sets, canonical golden JSON; rerun without `-update`. |
| Path containment and ownership | Storage adapter tests under `t.TempDir()` with traversal, symlink, device-like, and external-edit cases. Never use the real home directory. |
| Dry-run non-mutation | Fake `PrivilegedHost`, `Storage`, and journal; assert deterministic plan and zero mutation calls. |
| Secret non-persistence | Sentinel password passed through TUI/use-case/fake adapter; scan captured events, errors, plans, manifests, config, journal, backups, and golden output for absence. |
| Bubble Tea transitions | Direct `Model.Update()` tests for form, preview, confirmation, cancellation, and error states. Use `teatest` only for essential full interactions. |
| Renderer/parser profiles | Sanitized fixtures for each compatibility profile; byte-stable expected output and validator result. |
| Linux/SSH/command adapters | Integration tests behind `testing.Short()` using controlled containers/fixtures or dedicated labs; never the developer host by default. |
| Physical Pi compatibility | Separate opt-in lab suite keyed to an exact compatibility entry; attach cold-boot/GPIO/restore evidence to the catalog. |

Fixture groups:

- `testdata/facts/`: sanitized interface, route, mount, service, and legacy-state snapshots;
- `testdata/images/`: minimal synthetic partition/content descriptors and bounded corrupted inputs, not redistributed OS images;
- `testdata/config/`: expected dnsmasq, exports, systemd, boot, and mount fragments by profile;
- `testdata/manifests/`: canonical current and unsupported-version envelopes;
- `testdata/compatibility/`: complete, incomplete, contradictory, Pi 4, and Pi 5 experimental entries;
- `testdata/archives/`: tiny deterministic valid/corrupt archive fixtures.

Golden updates require the repository's explicit `-update` path, human diff inspection, and a second test run without `-update`. Fakes record typed calls, not command strings, so tests do not normalize unsafe shell behavior into the architecture.

## Error, cancellation, and observability contracts

Errors are typed as validation, conflict, unsupported, authentication, interrupted, adapter, validation-tool, health-check, rollback, or recovery-required. User-facing rendering includes action, affected owned resource, safe next step, and opaque operation ID; it excludes command internals and secrets.

Long-running ports accept `context.Context`. Cancellation is honored before a new side effect, but an atomic apply or rollback step may finish before returning. The journal distinguishes user cancellation, timeout, adapter failure, and process interruption.

Structured events contain operation ID, plan/step ID, capability, phase, result, duration, and redacted error class. They never contain passwords, raw generated configuration, private keys, complete remote output, or arbitrary argv.

The Prometheus boundary is an outbound application port with selected adapters. A future supported adapter may atomically publish bounded application-owned metrics for an external collector or configure a documented exporter. Metric names, labels, location/endpoint, freshness semantics, and validation must be a versioned contract. If no contract is configured and evidenced, monitoring is unavailable. The TUI neither scrapes nor alerts and need not remain running.

## Design decisions and rationale

### ADR-1: Hexagonal architecture with Bubble Tea as an adapter

**Decision:** Domain/application own workflows; Bubble Tea is replaceable input/output.

**Why:** It prevents UI event handlers from repeating the legacy script's direct host effects and gives deterministic test seams. The tradeoff is explicit mapping between TUI state and use-case DTOs.

### ADR-2: Typed effects above typed privileged operations

**Decision:** Domain plans describe effects; only a local adapter maps approved effects to fixed command invocations.

**Why:** Domain policy stays independent of Linux tooling while arbitrary shell and sudo remain structurally impossible. The tradeoff is adding a concrete type for every new privileged capability.

### ADR-3: Filesystem manifests and journals, not a database

**Decision:** Store canonical versioned metadata beneath the configured root using atomic writes and digests.

**Why:** The deployment is single-host and operator-owned. A database or service adds failure modes without solving a current requirement. The tradeoff is careful locking, atomicity, and schema migration discipline.

### ADR-4: Managed fragments rather than broad-file replacement

**Decision:** Own dedicated dnsmasq, exports, systemd, and optional network fragments and verify ownership digests.

**Why:** This preserves unrelated configuration and enables precise rollback. Some distributions or tools may not support a desired fragment mechanism; those environments stay unsupported until an adapter and evidence exist.

### ADR-5: Compatibility is data plus evidence

**Decision:** Physical Pi 5, GPIO, NFS, boot-layout, and firmware behavior is selected by a versioned compatibility entry.

**Why:** Repository evidence does not establish these facts. Data-driven fail-closed entries let physical validation add support without contaminating core policy with guesses.

### ADR-6: Backup scheduling is a CLI subcommand invoked by systemd

**Decision:** The same binary exposes a non-interactive backup runner; systemd owns scheduling.

**Why:** It avoids a resident TUI/daemon and reuses the same application policies. Concurrent operations require an application-owned lock and explicit busy result.

## Planned file changes by slice

| Slice | Expected change area |
| --- | --- |
| 0 | `go.mod`, `cmd/rpi-pxe`, core `internal/domain`, `internal/application`, minimal `internal/tui`, read-only/planning adapters, tests, fixtures. |
| 1 | `internal/adapters/linuxfacts`, `remote`, `images`, intake/discovery use cases and fixtures. |
| 2 | `host`, `pxe`, `nfs`, `network`, `systemd`, install transaction and rollback tests. |
| 3 | deployment use case, compatibility-selected client renderers, conflict sources, physical evidence records. |
| 4 | backup/archive/restore adapters, timer assets, retention and restore drill fixtures. |
| 5 | Prometheus adapter and lifecycle diagnostics. |

No legacy Bash file is modified or deleted by this design.

## Rollout and capability gates

1. Ship Slice 0 with all mutation capabilities unavailable and dry-run as the only plan outcome.
2. Add each outbound adapter behind an explicit composition/configuration capability flag.
3. Enable a capability only when unit/fixture tests, adapter validation, rollback evidence, and required compatibility entries pass.
4. Keep experimental compatibility entries visible as evidence status but non-deployable.
5. Run operational integration tests in disposable or dedicated environments; physical Pi runs supply evidence rather than hidden code constants.
6. Preserve the legacy script unchanged. Inventory warns on overlap and the Go application refuses ownership conflicts.
7. Never use the legacy script as rollback for Go-owned changes.

## Verification checklist

- Domain/application packages do not import Bubble Tea or adapter packages.
- TUI handlers invoke only inbound application interfaces.
- Slice 0 dry-run records zero mutation calls.
- Unsupported privileged variants and shell-shaped inputs are rejected before execution.
- Sentinel credentials are absent from every captured/persisted/emitted artifact.
- Plans and manifests are byte-deterministic under reordered equivalent inputs.
- Storage traversal, symlink escape, device, unmounted root, and external ownership conflicts fail closed.
- Pi 5/current OS/NFS/GPIO entries with missing physical evidence remain non-deployable.
- Interrupted journals produce a bounded resume, rollback, cleanup, or manual-recovery result; never implicit success.
- Backup retention acts only after candidate verification and retains the latest two verified archives.
- The backup timer works without Bubble Tea, and Prometheus monitoring works without the TUI process.

## Known risks and unresolved decisions

| Risk / decision | Architectural handling |
| --- | --- |
| Exact Pi 5 EEPROM, boot assets/protocol, NFS version/layout, and GPIO test are unknown. | Compatibility entries remain experimental/unsupported and deployment fails closed until physical evidence is attached. |
| Safe live-clone quiescence is unresolved. | `ConsistencyProfile` is required; absent or failed policy yields a non-deployable stage. |
| Image filesystem inspection without mounting needs a selected tool/library. | `ImageIntake` port isolates the choice; no operational import until bounded malformed-image tests and evidence pass. |
| Router reservation integration varies by vendor. | Reservation workflow is an adapter/data contract; manual instructions may be supported, while local static fallback requires separate recovery evidence. |
| Local privilege elevation mechanism is not yet selected. | Closed typed `PrivilegedHost` contract is fixed; no production apply composition until the mechanism proves allowlisting, input transport, cancellation, and audit behavior. |
| Archive format/compression and maximum size are unresolved. | Archive adapter is selected later; canonical manifest/checksum and verified-retention semantics are invariant. |
| Go cannot guarantee secret memory erasure. | Minimize lifetime/copies, structurally prevent serialization, avoid argv/files, and clear mutable buffers best-effort. |
| Network-affecting rollback may fail after connectivity loss. | Apply is blocked without an independent predeclared recovery route; incomplete rollback becomes explicit manual recovery. |

## Next step

Create implementation tasks beginning with the strict-TDD Slice 0 foundation. Tasks should keep operational adapters in later work units and preserve the compatibility workstream as a separate fail-closed prerequisite.
