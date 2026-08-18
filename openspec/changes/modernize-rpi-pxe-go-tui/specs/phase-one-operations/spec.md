# Phase-One Operations Specification

## Purpose

Define the complete phase-one product boundary beyond Slice 0. Operational slices MAY be implemented incrementally, but each capability MUST remain disabled until its stated validation, compatibility, rollback, and operational evidence gates pass. This specification does not invent Pi 5 boot behavior.

## Requirements

### Requirement: Interfaces and network facts are discovered

The system MUST enumerate usable Ethernet and Wi-Fi interfaces and derive address, CIDR, gateway, DNS, and candidate server facts without assuming `eth0`, a `/24`, IPv4-only probing, or a Raspberry Pi OUI list.

#### Scenario: Multiple interfaces are available

- GIVEN a host exposes multiple usable interfaces
- WHEN discovery runs
- THEN the application presents the interfaces and derived facts for operator confirmation and does not silently select `eth0` or overwrite unrelated network configuration

#### Scenario: Discovery is bounded

- GIVEN a LAN contains unreachable or non-Raspberry Pi devices
- WHEN discovery runs
- THEN probing is bounded, cancellable, and followed by authenticated inspection before a candidate is identified as a Raspberry Pi

### Requirement: Raspberry Pi inspection is authenticated and controlled

The system MUST verify a discovered candidate through a controlled transport and bounded allowlisted inspection, with explicit host-key and credential policy, timeouts, redacted errors, and cleanup. It MUST NOT require root SSH login or execute generated credential-bearing scripts.

#### Scenario: Candidate verification succeeds

- GIVEN a reachable candidate and operator-approved credentials
- WHEN controlled inspection runs
- THEN the system records only the required device facts, including model, OS, architecture, identity, and network facts, and identifies the device only when the evidence is sufficient

#### Scenario: Candidate verification fails

- GIVEN authentication, host-key verification, timeout, or inspection fails
- WHEN discovery evaluates the candidate
- THEN it reports an actionable failure, does not classify the candidate as verified, and performs no deployment mutation

### Requirement: Image clone and import are validated before deployment

The system MUST support remote clone using username/password and remote sudo through typed allowlisted operations, and local `.img` and `.img.xz` intake. It MUST validate integrity, architecture, supported OS, partition and boot/root content, capacity, checksums, and metadata without mounting or formatting server storage. Incomplete or inconsistent sources MUST not become deployable.

#### Scenario: Image import passes validation

- GIVEN an `.img` or `.img.xz` file and a valid already-mounted storage root
- WHEN intake validates and stages it
- THEN the system records a checksum, schema-versioned metadata, validated content facts, and an atomic deployable stage

#### Scenario: Image extension is misleading

- GIVEN a file has an accepted extension but fails content, architecture, OS, partition, capacity, or integrity validation
- WHEN intake runs
- THEN the source is rejected, its incomplete stage is non-deployable, and no client or host configuration changes

#### Scenario: Remote clone cannot establish consistency

- GIVEN a live source cannot meet the declared quiescence or consistency policy
- WHEN clone preflight runs
- THEN cloning is blocked or marked non-deployable with the reason; the system does not claim a valid image from partial data

### Requirement: Compatibility evidence gates Pi 4 and Pi 5 deployment

The system MUST maintain a versioned matrix covering supported current Raspberry Pi OS release and `arm64`, Pi 4 and Pi 5 variants, firmware/EEPROM prerequisites, boot protocol and assets, boot partition location, kernel/initramfs/command-line and mount behavior, NFS protocol/version, clone consistency, GPIO evidence, and backup/restore evidence. Each production entry MUST have authoritative prerequisite documentation, deterministic fixture tests, generated configuration validation, exact-environment integration evidence, cold network boot and health evidence, declared GPIO acceptance evidence, and backup/restore evidence.

#### Scenario: Complete matrix entry

- GIVEN a target combination has all applicable evidence gates passed
- WHEN deployment availability is evaluated
- THEN the combination may be presented as supported with its exact matrix identity and prerequisites

#### Scenario: Unsupported or experimental combination

- GIVEN any required Pi 4/Pi 5, OS, firmware, boot, NFS, GPIO, or restore evidence is missing or contradictory
- WHEN an operator selects that combination
- THEN the system presents it as experimental or unsupported and blocks deployment rather than guessing behavior

### Requirement: ProxyDHCP and TFTP coexist with the router

The system MUST preserve the existing router as DHCP authority, configure ProxyDHCP/TFTP only through staged validated configuration, preserve unrelated dnsmasq configuration, validate required boot assets and interface bindings, and avoid enabling a full DHCP server.

#### Scenario: ProxyDHCP plan is valid

- GIVEN a supported interface, storage root, boot assets, and compatibility entry are available
- WHEN server configuration is planned
- THEN the plan shows ProxyDHCP/TFTP effects, keeps router DHCP authoritative, and stages configuration for validation before apply

#### Scenario: DHCP takeover would occur

- GIVEN a proposed configuration would provide a full DHCP service or overwrite unrelated configuration
- WHEN validation runs
- THEN the configuration is rejected and no service change occurs

### Requirement: NFS and server configuration are safe and reversible

The system MUST generate scoped validated NFS exports and required system configuration from typed facts, use least-privilege policy, preserve unrelated configuration, and record exact files, services, and recovery state before apply. It MUST not perform blanket OS upgrades, broad purges, mandatory reboot, destructive uninstall, or automatic share mounting.

#### Scenario: Configuration apply succeeds

- GIVEN staged dnsmasq/TFTP, NFS, storage, and service configuration passes validation
- WHEN the operator confirms the plan
- THEN only declared changes are applied, health checks run, and the application records the resulting state and rollback metadata

#### Scenario: Service health fails

- GIVEN an apply or health check fails
- WHEN the workflow handles the failure
- THEN it stops before later steps, attempts bounded restoration, and reports any manual recovery route

### Requirement: Network setup prefers reservations and controls fallback

The system MUST keep router DHCP authoritative, derive technical network settings, present them for confirmation, and prefer a documented DHCP reservation workflow. A local static fallback MUST be clearly advanced, explicitly risk-confirmed, staged, rollbackable, and blocked when a safe recovery route is unavailable.

#### Scenario: Reservation-first workflow

- GIVEN the router or its documented operator workflow supports a reservation
- WHEN a deployment address is planned
- THEN the application presents the reservation instructions or integration result before offering a local static fallback

#### Scenario: Static fallback lacks recovery

- GIVEN no out-of-band or independent recovery route is available
- WHEN an operator selects local static configuration
- THEN the application refuses the fallback and leaves the network unchanged

### Requirement: New deployment separates identity changes from restore identity

The system MUST define and record identity fields for a new deployment and a full restore. A new deployment MAY change only explicitly approved identity and IP fields after conflict checks; a full restore MUST preserve recorded identity/network state and MUST block conflicts before mutation.

#### Scenario: New client deployment

- GIVEN a validated source, supported target, desired identity/IP, and no conflicts
- WHEN the operator confirms deployment
- THEN the system generates and validates server/client configuration, applies only approved identity changes, and records the deployment identity

#### Scenario: Identity-preserving client restore

- GIVEN a verified archive for one connected client
- WHEN restore preflight runs
- THEN the system preserves the archived identity/network fields, validates the connected target and capacity, and blocks any conflict before mutation

### Requirement: GPIO preservation requires observable evidence

For every enabled compatibility entry, the system MUST preserve GPIO-relevant device-tree overlays, packages, permissions, services, and configuration identified by that entry, and MUST require an observable GPIO acceptance test. Model detection alone MUST NOT establish GPIO support.

#### Scenario: GPIO evidence passes

- GIVEN a source and target match a supported matrix entry
- WHEN deployment or restore verification runs
- THEN the declared GPIO acceptance test passes and the result is recorded with the compatibility evidence

#### Scenario: GPIO evidence is absent

- GIVEN the system can identify a Pi model but lacks declared GPIO evidence for the exact OS/firmware combination
- WHEN deployment is requested
- THEN deployment is blocked as unsupported

### Requirement: Backups are scheduled, verified, and retained safely

The system MUST create compressed backups every five days through a systemd timer, retain the latest two verified archives, and include a manifest, checksums, schema version, server configuration, images, PXE assets, and every deployed client filesystem. Archives MUST remain local and exportable, and an unverified archive MUST never cause deletion of a known-good archive.

#### Scenario: Verified backup enters retention

- GIVEN the scheduled backup can read all declared scope
- WHEN archive creation and verification complete
- THEN the archive is marked verified, its manifest and checksums are recorded, and retention may remove only older eligible verified archives while retaining the latest two

#### Scenario: Backup verification fails

- GIVEN archive creation completes but checksum, manifest, scope, or consistency verification fails
- WHEN retention runs
- THEN the archive is not eligible for retention replacement or deletion of known-good archives, and the failure is reported

### Requirement: Server and client restore are explicit and preflighted

The system MUST support complete-server restore and one selected connected-client restore from a verified archive. Restore MUST declare scope, validate archive integrity, capacity, compatibility, identity policy, conflicts, and recovery path before mutation, and MUST stop on failed health checks.

#### Scenario: Complete-server restore

- GIVEN a verified archive and a declared complete-server scope
- WHEN preflight and confirmation succeed
- THEN the system restores the declared server configuration, images, PXE assets, and client records with rollback metadata and validates service health before completion

#### Scenario: Ambiguous restore target

- GIVEN multiple possible client targets or incomplete archive metadata
- WHEN restore preflight runs
- THEN the system requires an unambiguous target or blocks the restore without changing state

### Requirement: Prometheus integration is an external monitoring boundary

The system MUST expose or configure a documented, testable Prometheus-compatible health/metrics integration point, while Prometheus owns collection, alerting, and continuous monitoring. The TUI MUST NOT need to remain running as the monitoring service.

#### Scenario: Metrics integration is configured

- GIVEN the selected deployment supports the declared monitoring contract
- WHEN the operator applies monitoring configuration
- THEN the application validates the endpoint or exporter configuration and exposes testable health/metrics without starting an in-TUI monitoring loop

#### Scenario: Monitoring contract is undefined

- GIVEN no compatible metrics contract exists for the environment
- WHEN monitoring is requested
- THEN the application reports the capability as unavailable and does not claim Prometheus support

### Requirement: Operational workflows retain rollback and interruption evidence

Every host-mutating operational slice MUST stage and validate changes before apply, capture versioned rollback state, use a recovery route independent of the changed connection for network-affecting work, mark incomplete image/archive/deployment stages as non-deployable, and never proceed after a failed health check.

#### Scenario: Operation is interrupted

- GIVEN a clone, configuration, deployment, backup, or restore is interrupted
- WHEN the application resumes or inventories state
- THEN it identifies incomplete owned state, preserves recovery metadata, does not treat partial data as deployable or verified, and presents an actionable continuation or cleanup plan
