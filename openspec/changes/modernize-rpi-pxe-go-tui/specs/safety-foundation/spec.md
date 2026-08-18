# Safety Foundation Specification

## Purpose

Establish the non-destructive Go/Bubble Tea foundation for safe Raspberry Pi PXE administration. Slice 0 is accepted independently; it defines testable boundaries and plans but does not enable host mutation or claim operational Pi 4/Pi 5 support.

## Requirements

### Requirement: Slice 0 scope is non-destructive

Slice 0 MUST provide the executable foundation, domain models, external-effect interfaces, validation rules, and dry-run/inventory workflow without performing operational host mutation.

#### Scenario: Slice 0 acceptance

- GIVEN the Go module and application are present
- WHEN an operator runs the inventory or dry-run workflow
- THEN the application returns facts, validation results, and a reviewable plan without changing packages, services, network configuration, storage, images, deployments, or credentials

#### Scenario: Later operational capability is not implied

- GIVEN a compatibility entry or operational adapter has not passed its required evidence gates
- WHEN the operator requests that capability
- THEN the application reports it as unavailable or unsupported and performs no mutation

### Requirement: Layer boundaries protect host effects

The system MUST keep Bubble Tea UI code separate from application and domain logic, and MUST expose filesystem, command, network, remote, and host-mutation effects through interfaces suitable for deterministic tests.

#### Scenario: UI submits a workflow

- GIVEN an operator completes a TUI form
- WHEN the workflow is submitted
- THEN the UI passes typed inputs to an application use case and does not execute commands or mutate files directly

### Requirement: Privileged operations are typed and allowlisted

The system MUST represent each privileged operation as a typed allowlisted operation, reject arbitrary command strings and unrestricted sudo, support cancellation where possible, and emit structured logs without secrets.

#### Scenario: Unsupported operation is rejected

- GIVEN an input attempts to supply a shell fragment, unapproved executable, or unapproved argument form
- WHEN the privileged adapter receives it
- THEN it rejects the operation before execution and records a redacted actionable error

#### Scenario: Approved operation is planned

- GIVEN a typed operation is in the allowlist
- WHEN dry-run evaluates it
- THEN the plan identifies the operation and expected effect without executing it

### Requirement: Credential lifecycle is ephemeral

The system MUST mask credentials in the TUI, retain them only in memory for the active operation, avoid placing them in argv where practicable, and exclude them from logs, generated scripts, configuration, manifests, backups, crash output, and dry-run plans.

#### Scenario: Credentialed clone completes

- GIVEN an operator supplies a username and password for a clone
- WHEN the operation is planned, executed, logged, and archived
- THEN the password is masked in the UI and absent from every persisted or emitted artifact

#### Scenario: Credentialed operation is cancelled

- GIVEN a credentialed operation is cancelled or fails
- WHEN the application releases its operation state
- THEN no credential-bearing temporary script, file, manifest, or log remains

### Requirement: Novice workflows show consequences before mutation

Every future mutating workflow MUST collect only meaningful normal-path inputs, derive technical settings, show affected resources and privileged/destructive effects, require explicit final confirmation, support safe cancellation, and report actionable errors and recovery state.

#### Scenario: Normal deployment preview

- GIVEN a novice supplies a device name, source image or clone source, discovered target, desired IP, and administration credentials
- WHEN the application prepares the deployment
- THEN it derives technical settings, displays the plan and risks in plain language, and does not mutate until final confirmation

### Requirement: Storage paths are already-mounted and contained

The system MUST accept only a configured local path proven to be already mounted, writable with approved ownership, sufficiently capacious for the requested operation, and contained beneath the configured storage root. It MUST reject device nodes and MUST never format, partition, mount, or unmount storage or shares.

#### Scenario: Valid storage root

- GIVEN a local filesystem path is already mounted and satisfies ownership, capacity, and containment checks
- WHEN inventory validates it
- THEN the path is accepted as a storage root and its derived image, client, backup, and staging paths remain contained beneath it

#### Scenario: Unsafe storage input

- GIVEN an input names a block device, an unmounted path, an escaping path, or an operation requiring mount/format
- WHEN validation runs
- THEN validation fails closed and no storage operation is executed

### Requirement: Plans, paths, and destructive targets are deterministic

The system MUST use validated typed paths, deterministic plan and manifest representations, metadata-backed destructive targets, and atomic staging where supported. It MUST retain rollback metadata for any future mutation.

#### Scenario: Path escape is attempted

- GIVEN an image, client, backup, or staging name contains traversal or resolves outside the storage root
- WHEN the path is resolved
- THEN the application rejects it before filesystem access or planning

#### Scenario: Failed staged apply

- GIVEN a future configuration change fails validation or health checks
- WHEN the application evaluates the failure
- THEN it does not continue to later steps, preserves or restores the prior state where possible, and reports manual recovery steps when restoration is incomplete

### Requirement: Identity and IP conflicts fail closed

The system MUST model deployment identity and network address separately, check active deployments, discovered devices, reservations, and restore metadata before mutation, and block duplicate, stale-ambiguous, or unverifiable conflicts.

#### Scenario: New deployment conflict

- GIVEN a requested identity or IP matches an active or ambiguous existing record
- WHEN a deployment plan is created
- THEN the plan is rejected before mutation and identifies the conflict

#### Scenario: Full restore conflict

- GIVEN a verified restore contains preserved identity or network state that conflicts with an active deployment
- WHEN restore preflight runs
- THEN restore is blocked and no identity or network state is changed

### Requirement: Compatibility evidence is explicit and fail-closed

The system MUST represent compatibility evidence as versioned data. It MUST not infer support from model detection, file presence, or apparent command success. Unknown or incomplete evidence MUST remain experimental or unsupported and MUST block production deployment.

#### Scenario: Incomplete Pi 5 evidence

- GIVEN a Raspberry Pi 5/current Raspberry Pi OS combination lacks an approved evidence record for firmware, boot protocol, NFS behavior, and GPIO acceptance
- WHEN deployment availability is evaluated
- THEN the combination is not presented as production-ready and deployment is blocked

### Requirement: Tests prove safety boundaries

The foundation MUST include behavior-focused tests for validation, secret non-persistence, allowlist rejection, path containment, conflict detection, deterministic plans, and dry-run non-mutation. Tests MUST use fakes around external effects and temporary directories for filesystem cases.

#### Scenario: Dry-run mutation proof

- GIVEN a fake host-mutation boundary and a mutating workflow
- WHEN the workflow runs in dry-run mode
- THEN the returned plan is deterministic and the fake records zero mutation calls

### Requirement: Legacy state is discovered but not silently migrated

The system MUST detect and report potential legacy `/PXE`, `/NFSPXE`, directory-image, `RPi-PXE.conf`, Samba/NAS, and export state, but MUST NOT import, overwrite, delete, or claim ownership of that state without a later evidence-backed migration specification.

#### Scenario: Legacy coexistence

- GIVEN legacy paths or configuration are present
- WHEN inventory runs
- THEN the application reports coexistence risks and leaves the legacy state unchanged
