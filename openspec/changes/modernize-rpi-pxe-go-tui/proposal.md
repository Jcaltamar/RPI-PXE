# Modernize RPi-PXE with a safe Go TUI

## Decision summary

Replace the legacy root-run `RPi-PXE.sh` workflow with a Go and Bubble Tea application for novice operators managing Raspberry Pi 4 and Raspberry Pi 5 network-boot clients on current 64-bit Raspberry Pi OS.

The product will preserve the core PXE/NFS outcome while replacing unsafe interaction and execution boundaries. It will guide operators through discovery, image intake, server preparation, deployment, backup, and restore while deriving technical settings, limiting privileged operations, protecting credentials, and providing dry-run, verification, and rollback paths.

This proposal does **not** claim that Raspberry Pi 5 or current Raspberry Pi OS network boot is already understood. A tested compatibility matrix and integration evidence are prerequisites for enabling deployment paths for each supported combination.

## Intent

The existing 1,616-line Bash program mixes menus, shell interpolation, credentials, host networking, package management, filesystem mutation, remote access, imaging, deployment, deletion, and uninstall in one root-owned process. It assumes legacy paths and infrastructure such as `eth0`, `/PXE`, `/NFSPXE`, fixed `/24` discovery, directory-based images, and partially inconsistent NFS and boot layouts.

This creates three product problems:

1. **Novice operators cannot safely reason about consequences.** The script exposes implementation details while hiding the blast radius and recovery path of host mutations.
2. **The current security model is unacceptable.** It persists plaintext credentials, recommends root SSH, interpolates user input into shell and paths, applies broad permissions, and permits destructive operations without transactional recovery.
3. **Current hardware and OS compatibility is unproven.** Pi 5 firmware prerequisites, current boot assets, NFS boot behavior, GPIO preservation, and modern Raspberry Pi OS layouts are not established by repository evidence.

The modernization will make operations explicit, bounded, testable, and recoverable before expanding operational coverage.

## Target users and situations

The primary user is a novice Raspberry Pi administrator who can identify the desired device and outcome but should not need to understand dnsmasq syntax, NFS exports, boot partition variants, interface naming, CIDR derivation, or shell command composition.

The product is intended for these moments:

- preparing a server that coexists with an existing router-managed DHCP network;
- discovering and inspecting a Raspberry Pi 4 or Pi 5 on the LAN;
- cloning a connected Pi or importing a `.img`/`.img.xz` image;
- deploying a new network-boot client with a chosen identity and address;
- creating verified recoverable backups;
- restoring the complete server or one selected connected client without creating identity or IP conflicts.

## Product outcomes

After the modernization, an operator should be able to:

- use a guided TUI that asks only for meaningful product inputs and clearly previews consequences;
- enumerate usable Ethernet and Wi-Fi interfaces without assumptions about interface names, subnet size, or OUIs;
- use an already-mounted local storage path without the application formatting or mounting storage;
- clone through authenticated SSH with username/password and remote sudo, or import a validated `.img`/`.img.xz` file;
- keep credentials masked in the UI, in memory only for the active operation, and absent from logs, configuration, manifests, and backups;
- configure ProxyDHCP/TFTP while preserving the existing router as DHCP authority;
- prefer a documented DHCP reservation workflow and expose local static configuration only as an advanced, explicitly confirmed fallback;
- deploy a new client with conflict-checked identity and address changes, or perform an identity-preserving full restore;
- preserve and verify GPIO-relevant boot configuration, device-tree overlays, packages, permissions, and services for supported combinations;
- create compressed backups every five days, retain the latest two **verified** archives, export them, and restore from them;
- integrate with Prometheus through a defined health/metrics boundary while leaving continuous monitoring and alerting outside the TUI.

## Phase-one scope

Phase one establishes the complete safe product path, but it will be delivered as reviewable slices rather than one implementation work unit.

### Included capabilities

| Area | Phase-one boundary |
| --- | --- |
| Application foundation | Go module, Bubble Tea workflow shell, domain/application boundaries, cancellable operations, typed errors, redacted structured logs, and test seams for all external effects. |
| Safety and inventory | Non-mutating dry-run/inventory, interface and host fact discovery, already-mounted storage validation, path containment, command allowlisting, conflict policy, staged plans, and rollback metadata. |
| Device discovery | Bounded and cancellable LAN probing followed by authenticated Raspberry Pi inspection; no fixed `/24`, `eth0`, or OUI-only trust. |
| Image intake | Remote clone using username/password plus remote sudo, and local `.img`/`.img.xz` import with integrity, architecture, OS, partition/content, capacity, and compatibility validation. |
| Server setup | Required packages only; generated and validated dnsmasq ProxyDHCP/TFTP, NFS exports, storage layout, and systemd configuration; no blanket OS upgrade. |
| Network setup | Existing router remains DHCP authority; DHCP reservation is preferred; derived settings are shown for confirmation; advanced local static fallback requires an explicit risk acknowledgement and rollback plan. |
| Deployment | New Pi 4/Pi 5 arm64 deployment from a validated source, automatic server/client configuration, identity/IP conflict prevention, and GPIO preservation evidence. |
| Backup | Verified compressed archive every five days through a systemd timer; retain the latest two verified archives; include manifest, checksums, schema version, server configuration, images, PXE assets, and deployed client filesystems. |
| Restore | Restore the complete server or one selected connected client; full restore preserves recorded identity/network state and blocks conflicts before mutation. |
| Monitoring boundary | Expose or configure a documented Prometheus-compatible health/metrics integration point; Prometheus owns collection, alerts, and continuous monitoring. |

### Inputs intentionally kept small

For a normal new deployment, the TUI should request only the device name, base image or clone source, discovered target, desired IP, administration credentials, and final confirmation. Technical network, boot, storage, and service details should be derived, validated, and previewed. Advanced overrides must be clearly separated from the normal path.

## First implementation route

The first implementation route is **Slice 0: safety and executable foundation**, not the entire phase-one product.

It should produce one reviewable, non-destructive increment:

- initialize the Go module and establish `cmd/` and `internal/` boundaries;
- define domain models for images, devices, deployments, identities, plans, backups, and compatibility evidence;
- define interfaces for command execution, filesystem access, network facts, remote access, and host mutation;
- implement and test input validation, secret redaction/non-persistence, privileged-operation allowlisting, storage path containment, identity/IP conflict detection, and deterministic plan/config models;
- expose a dry-run/inventory workflow that performs no host mutation.

Operational adapters, image extraction, package installation, service mutation, deployment, and restore belong in later work units. If task planning forecasts more than 400 authored changed lines, `delivery_strategy=ask-on-risk` requires a user decision before apply; tasks should otherwise be split into future-PR-ready work units with tests and rollback evidence kept beside each behavior.

## Product capabilities and acceptance boundaries

| Capability | Accepted when | Not accepted when |
| --- | --- | --- |
| Safe interaction | The TUI previews the plan, clearly identifies privileged/destructive effects, masks secrets, supports cancellation where safe, and records actionable errors. | UI code invokes shell commands or mutates host files directly. |
| Privileged execution | Every operation is typed, narrowly allowlisted, cancellable where possible, and logged without secrets. | Arbitrary shell strings, unrestricted sudo, root-owned UI execution, or root SSH is required. |
| Storage | A configured local path is proven to be already mounted, writable with approved ownership, sufficiently capacious, and path-contained. | The application formats, partitions, mounts, unmounts, or accepts a device node as storage. |
| Discovery | Interfaces are enumerated; probing is bounded; candidates are authenticated and inspected before being called Raspberry Pis. | Discovery assumes `eth0`, `/24`, or trusts only MAC OUI data. |
| Image intake | Source integrity, arm64/current OS compatibility, boot/root content, capacity, checksums, and metadata are validated without mounting or formatting disks. | File extension alone is treated as validation, or unsupported content reaches deployment. |
| Network configuration | Router DHCP remains authoritative; ProxyDHCP/TFTP config is staged and validated; reservation-first guidance is explicit. | A full DHCP server is enabled or unrelated host configuration is overwritten. |
| Deployment | Supported Pi/OS/firmware evidence exists; generated client/server configuration validates; conflicts are blocked; health checks pass; rollback data exists. | The combination is unknown, GPIO support is inferred rather than evidenced, or a failed health check is ignored. |
| Backup | Archive manifest and checksums verify before it counts toward retention; only after verification may older eligible archives be removed. | An unverified archive causes deletion of the previous verified recovery point. |
| Restore | Scope and identity policy are explicit; archive verification passes; conflicts and capacity are checked before mutation; a recovery path is presented. | A restore silently changes preserved identity or overwrites a conflicting active deployment. |
| Monitoring | The integration contract and emitted health/metrics are testable and documented. | The TUI becomes a continuous monitoring or alerting service. |

## Safety principles

1. **Plan before mutation.** Every mutating workflow must derive facts, validate inputs, show an effect summary, and construct a rollback plan before privileged execution.
2. **Least privilege by construction.** UI and domain code cannot execute commands. Privileged adapters accept typed operations, not user-supplied shell.
3. **Secrets are ephemeral.** Passwords remain masked and in memory only for the active operation. They must never appear in argv where avoidable, logs, generated scripts, manifests, configuration, backups, or crash output.
4. **Contain every path.** Image, client, backup, and staging paths must remain beneath the configured storage root. Destructive operations require metadata-backed targets and explicit confirmation.
5. **Stage, validate, back up, then apply.** Configuration changes must preserve unrelated configuration, use validation tools where available, and apply atomically when the target supports it.
6. **Fail closed on compatibility and identity.** Unknown boot combinations, duplicate identities, duplicate addresses, stale reservations, ambiguous restore targets, and unverifiable images block mutation.
7. **No hidden infrastructure takeover.** The product must not replace router DHCP, perform broad OS upgrades, reboot automatically, or enable unrelated services without an explicit future decision.
8. **Evidence over inference.** Model detection, file presence, or apparent success alone cannot prove boot or GPIO compatibility.

## Compatibility validation prerequisite

Compatibility is a dedicated prerequisite/workstream, not an implementation assumption.

Before deployment is enabled for any target combination, evidence must establish a versioned compatibility matrix covering:

- supported current Raspberry Pi OS release and `arm64` architecture;
- Raspberry Pi 4 and Raspberry Pi 5 model variants;
- EEPROM/firmware and network-boot prerequisites;
- required boot protocol and assets, including whether TFTP alone is sufficient;
- boot partition location and the relevant firmware, kernel, initramfs, command-line, and mount configuration;
- required NFS protocol/version and boot mount behavior;
- live-clone consistency expectations;
- GPIO-relevant overlays, packages, permissions, services, and an observable GPIO acceptance test.

Evidence gates for a matrix entry are:

1. documented prerequisites from authoritative upstream sources;
2. deterministic fixture tests for parsing and configuration generation;
3. generated dnsmasq/NFS/client configuration validation;
4. an integration run on the exact Pi model, OS release, architecture, and firmware combination;
5. successful cold network boot and post-boot health checks;
6. GPIO acceptance evidence for the declared GPIO support level;
7. backup and restore evidence for that supported combination.

A matrix entry without all applicable evidence remains `experimental` or `unsupported` and must not be presented as production-ready. Exact Pi 5/current OS details will be resolved by this workstream; this proposal does not silently select them.

## Migration strategy

Migration follows additive, reversible slices:

1. **Safety foundation:** create the testable Go architecture and dry-run inventory with no host mutation.
2. **Discovery and image intake:** add interface discovery, authenticated inspection, import/clone staging, metadata, and checksums.
3. **Safe server configuration:** add staged package/service/configuration plans with validation and rollback.
4. **New-client deployment:** enable only compatibility-matrix combinations that have passed their evidence gates.
5. **Backup and restore:** add verified archives, retention, complete-server restore, and selected-client identity-preserving restore.
6. **Lifecycle and observability hardening:** add safe decommissioning, interruption recovery, audit records, and the Prometheus boundary.

The legacy script remains available and unchanged during the additive migration, but it is not a rollback engine for Go-managed mutations. New state must use versioned manifests so later slices can detect ownership and avoid modifying unrelated legacy state.

Existing `/PXE`, `/NFSPXE`, directory images, `RPi-PXE.conf`, Samba/NAS settings, and manually edited exports are **discovered but not imported or mutated** in phase one unless a later specification defines an evidence-backed migration format. Coexistence checks must prevent the Go application from claiming conflicting paths or service configuration.

## Rollback posture

- Every host-mutating work unit must name the exact files, service state, package effects, and deployment records it can restore independently.
- Before changing existing configuration, the application must capture a versioned backup and enough service/network state to restore the prior state.
- Configuration must be rendered to staging and validated before activation. Failed validation produces no host mutation.
- If activation or health checks fail, the application must attempt bounded restoration of the previous configuration and report any manual recovery steps; it must not continue to later steps.
- Network-affecting changes require a predeclared recovery route that does not depend solely on the connection being modified.
- Image intake and deployment use atomic staging where possible; incomplete stages are marked and never treated as deployable.
- Backup retention never removes the last known-good verified recovery points because a new archive exists but failed verification.
- The legacy Bash script must not be automatically deleted, edited, or used to reverse Go-owned operations.
- Removing the Go application must not imply deleting images, deployments, backups, or unrelated system configuration. Destructive uninstall is outside phase one.

## Affected areas

- New Go module and executable under `cmd/rpi-pxe`.
- New internal boundaries for TUI, application/domain logic, discovery, image intake, remote access, PXE/NFS/network rendering, storage, backup/restore, system adapters, and monitoring integration.
- Host integration with package management, dnsmasq/TFTP, NFS, systemd services/timers, network fact discovery, SSH/remote sudo, archive tools, and configured local storage.
- Versioned application metadata, compatibility evidence, deployment manifests, and backup manifests.
- The legacy `RPi-PXE.sh` as behavior evidence and a coexistence risk, not as code to extend in the first route.

## Non-goals

Phase one will not:

- format, partition, mount, or unmount disks, filesystems, or network shares;
- replace the router as DHCP authority or run a full DHCP server;
- assume `eth0`, one interface, a `/24`, fixed Raspberry Pi OUIs, or one boot layout;
- support Raspberry Pi models other than Pi 4 and Pi 5, or non-64-bit Raspberry Pi OS;
- enable root SSH, persist credentials, recreate plaintext Samba/NAS credentials, or accept arbitrary shell/sudo commands;
- perform blanket `upgrade`/`dist-upgrade`, broad package purges, mandatory reboot, destructive uninstall, or automatic deletion of legacy data;
- implement continuous monitoring, alerting, or a Prometheus server inside the TUI;
- promise transparent import of legacy `/PXE`, `/NFSPXE`, directory images, configuration, or exports before migration rules exist;
- promise production support for a Pi/OS/firmware/network-boot combination before its compatibility evidence gates pass;
- initialize Git or define Git-based delivery mechanics;
- fit all product capabilities into one implementation work unit.

## Risks and mitigations

| Risk | Level | Mitigation |
| --- | --- | --- |
| Pi 5/current OS clients fail to boot because prerequisites are unknown. | Critical | Compatibility matrix and physical integration evidence gate deployment enablement. |
| Privileged or remote operations recreate shell injection or secret exposure. | High | Typed adapters, strict allowlists, in-memory credentials, redaction tests, no generated credential-bearing scripts. |
| Network changes disconnect the server or interfere with router DHCP. | High | ProxyDHCP-only policy, reservation-first setup, staged validation, explicit advanced fallback, out-of-band recovery plan. |
| Restore creates duplicate identity, keys, hostname, or address. | High | Versioned identity model, active conflict checks, and separate new-deployment versus full-restore policies. |
| Live clone or backup is internally inconsistent. | High | Define quiescence/consistency policy, verify manifests/checksums, and fail closed when consistency cannot be established. |
| Legacy and Go-managed state overlap. | Medium | Discover and report legacy roots/configuration; do not import or mutate them without a later migration specification. |
| The first change becomes too large to review safely. | Medium | Start with non-destructive Slice 0, keep behavior/tests/docs together, forecast authored changed lines, and ask before exceeding 400 lines. |
| Strict TDD starts without an existing module or harness. | Medium | The foundation slice creates the module and test seams before operational adapters. |

## Success criteria

Phase one is successful when:

- a novice operator can complete supported normal workflows without entering shell commands or manually editing generated configuration;
- 100% of privileged operation types are represented by allowlisted typed operations and covered by rejection tests for unsupported input;
- credential persistence tests find no secrets in application files, logs, manifests, backups, or generated configuration;
- dry-run performs no host mutation and produces a reviewable plan for every mutating workflow;
- interface and LAN discovery works without `eth0`, `/24`, or OUI-only assumptions in the supported test environments;
- every enabled Pi 4/Pi 5 deployment combination has a complete compatibility evidence record and passes cold network boot, health, and declared GPIO checks;
- configuration apply failures preserve or restore prior dnsmasq, NFS, network, and service state with actionable recovery output;
- identity/IP conflicts are detected before mutation in new deployment and restore scenarios;
- scheduled backups run every five days, retain the latest two verified archives, and never discard known-good archives because an unverified archive was created;
- complete-server and selected-client restore drills pass using verified archives for supported combinations;
- the Prometheus boundary is documented and emits testable health/metrics without requiring the TUI to remain running;
- implementation work remains divided into independently testable and rollbackable units, with an explicit decision before any planned unit exceeds the 400-line review budget.

## Proposal question round

Automatic execution prevented a live product question round. The following decisions remain intentionally open and must be resolved in specifications/design or by explicit user review; they are not silently assumed here:

1. Which exact current Raspberry Pi OS release(s), Pi 4/Pi 5 variants, EEPROM/firmware versions, boot protocol/assets, and NFS versions will form the first compatibility matrix entries?
2. What exact identity fields must change for a new deployment and remain fixed for a full restore (hostname, machine-id, SSH host keys, serial mapping, reservation, and application metadata)?
3. What source consistency/quiescence rule makes a remote live clone or backup acceptable, and what should happen when it cannot be achieved?
4. Which already-mounted storage path/filesystem constraints and which manual router-reservation workflow are acceptable for the first supported environment?
5. What concrete Prometheus integration contract and GPIO acceptance test define success for each supported OS/hardware combination?

Until corrected, the proposal assumes these are gated decisions: the safety foundation may proceed, but no operational path that depends on an unresolved answer may be represented as supported.

## Next step

Create RFC 2119 specifications with Given/When/Then scenarios for the safety foundation and phase-one capability boundaries. In parallel, begin the compatibility validation workstream. Design should then define package boundaries and sequence diagrams for installation, clone/import deployment, and restore without enabling unsupported combinations.
