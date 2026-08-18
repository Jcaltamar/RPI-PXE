# Exploration: Modernize RPi-PXE with Go + Bubble Tea

## Executive summary

The legacy `RPi-PXE.sh` is a root-run, menu-driven Bash program that combines installation, host/network mutation, image capture, deployment, discovery, deletion, and uninstall in one 1,616-line script. Its operational model is tightly coupled to `/PXE`, `/NFSPXE`, `eth0`, legacy Raspberry Pi boot paths, NFS-root booting, and unvalidated shell interpolation. It does not provide the requested image-file import, safe credential handling, backup/restore, identity-aware recovery, or Raspberry Pi 5/current 64-bit Raspberry Pi OS compatibility guarantees.

The migration should preserve the core PXE/NFS outcome while replacing the interaction and execution boundaries: a Bubble Tea workflow collects and validates a small set of operator inputs; Go adapters discover devices, inspect images, invoke allowlisted privileged operations, render dnsmasq/NFS/network/systemd configuration, deploy prepared client trees, and record metadata needed for backup/restore and conflict prevention. The first slice should establish safe boundaries and a testable domain model before enabling destructive host changes.

## Scope and evidence basis

### Evidence read

- `openspec/config.yaml`
  - Target stack: Go 1.26.0 + Bubble Tea.
  - No `go.mod`, Go packages, tests, linter, or existing executable are present.
  - Strict TDD is enabled; configured runner is `go test ./...` but currently unavailable.
  - OpenSpec requires Given/When/Then scenarios, RFC 2119 keywords, architecture rationale, sequence diagrams for complex flows, and small hierarchical tasks.
- `RPi-PXE.sh`
  - Complete 1,616-line legacy script read, including all functions and execution guard.

### Product decisions treated as requirements

This exploration incorporates the supplied decisions: current Raspberry Pi OS 64-bit; phase-one Raspberry Pi 4/5 clients; working GPIO; LAN cloning with username/password and remote sudo or `.img`/`.img.xz` import; masked non-persistent credentials; allowlisted sudo; no disk formatting/mounting; existing router remains DHCP authority; ProxyDHCP/TFTP dnsmasq; interface enumeration; DHCP reservation before advanced local static fallback; derived technical details; automatic server/client configuration; new deployment versus identity-preserving full restore; five-day compressed backups retaining two verified archives; complete-server or one-client restore; Prometheus monitoring boundary; and no Git initialization.

## Legacy behavior inventory (evidence)

| Legacy function / area | Current behavior | Migration significance |
| --- | --- | --- |
| `mainMenu` | Numeric recursive menu for install, uninstall, server info, hostname, scan, remote details, image, deploy, delete image, delete client, quit. | Replace with explicit stateful workflows; avoid recursion and hidden side effects. |
| Root guard | Exits unless `id -u` is 0; tells operator to run the whole script with `sudo`. | Go should use narrowly scoped privileged operations rather than making credentials and all UI execution root-owned. |
| `installPXE` package phase | Runs `apt-get update`, `upgrade`, `dist-upgrade`; installs NFS kernel server, Samba, CIFS utils, dnsmasq; autore moves packages. | Installation must be idempotent, observable, rollback-aware, and must not silently upgrade the whole OS. Samba/CIFS are not part of the requested first-phase storage contract. |
| Installation method selection | Offers NAS, formatted local hard drive, or boot device. Persists `Method` in `RPi-PXE.conf`. | New product requires an already-mounted local storage path and explicitly forbids format/mount. NAS/Samba migration compatibility needs an explicit decision or non-goal. |
| Storage setup | Creates `/PXE`, `/PXE/boot`, `/PXE/filesystems`, `/PXE/images/...`; for NAS creates `/NFSPXE`; recursively applies `chmod -R 777`. | Storage root must be discovered/validated, not assumed; permissions and ownership need least-privilege rules. |
| Method 2 disk handling | Lists block devices, accepts arbitrary input, runs `mkfs -t ext4`, edits `/etc/fstab`, then `mount -a`. | Directly conflicts with the no-format/no-mount requirement. Must not be carried forward. |
| NAS handling | Stores NAS IP, NFS path, Samba path, username, and plaintext password in `RPi-PXE.conf`; writes plaintext CIFS credentials to `/etc/fstab`; mounts/unmounts shares. | Credentials are exposed and persistence is unsafe. First phase should not reproduce this path. |
| NFS exports | Adds wildcard or operator-entered client/network exports with `rw,sync,no_subtree_check,no_root_squash`; runs `exportfs -ar`. | `no_root_squash` is high risk; exports must be generated from validated identities/addresses with safer defaults and conflict checks. |
| dnsmasq setup | Replaces `/etc/dnsmasq.conf` with `port=0`, `dhcp-range=<broadcast>,proxy`, TFTP enabled, `/PXE/boot` root, and Raspberry Pi PXE service. | Preserve ProxyDHCP/TFTP intent, but derive interface/address details, avoid replacing unrelated configuration, and account for current Pi boot firmware behavior. |
| Network setup | Writes `10-eth0.netdev` and `11-eth0.netdev`, disables DHCP on `eth0`, derives gateway/DNS, edits `resolved.conf`. | Hard-coded `eth0` and networkd assumptions are incompatible with interface enumeration and can disrupt the host. DHCP reservation is the preferred stable-IP path. |
| Service enablement | Enables dnsmasq, rpcbind, NFS, Samba, and systemd-networkd, then reboots. | Must configure only required services, verify them, and avoid mandatory reboot where possible. Prometheus is external monitoring, not a TUI-owned service. |
| `identifyPis` | Assumes `/24`, derives network from `eth0` and default gateway, asynchronously pings `.1`–`.254`, then filters `arp -a` output by a fixed list of Raspberry Pi OUIs. | Discovery is slow, race-prone, IPv4/ARP-only, interface-specific, and incomplete for Pi 5/current environments. Need bounded, cancellable discovery and SSH/identity verification. |
| `getDetailsAboutPi` | Accepts IP/user, generates a temporary `script.sh`, SSHes with `ssh user@ip`, reads remote hostname, OS, CPU, serial, MAC; no password flow or host-key policy is defined. | Remote inspection must use a controlled transport, masked credentials, bounded commands, host-key/user confirmation policy, and no temporary credential-bearing scripts. |
| `makeImage` | Requires root SSH login and tells the operator to enable `PermitRootLogin yes`; creates a temporary remote script; mounts server NFS at `/PXE`; copies `/boot/firmware` and the full root filesystem with `rsync --exclude PXE`; unmounts and removes temporary paths. | Unsafe root-login guidance, incomplete error handling, NFS dependency, and whole-filesystem copy semantics need replacement by an allowlisted remote-sudo capture pipeline. GPIO files/configuration must be preserved. |
| `deployImage` | Selects a previously directory-based image and serial number; copies boot/filesystem trees; rewrites `cmdline.txt`; edits client `fstab`; disables resize helpers; enables SSH through boot markers/`rc.local`; appends NFS exports; permits unrestricted or operator-entered access. | Current path uses legacy `/boot` assumptions, unsafe text substitutions, NFS v3 in NAS branch versus v4.1 elsewhere, and serial-number identity only. Must support Pi 4/5 boot layout, identity/IP changes, GPIO, and conflict-safe deployment. |
| Image validation | Image names are free-form directory names; duplicate/existence checks are minimal. | Imported `.img`/`.img.xz` requires format, partition, architecture, OS, integrity, capacity, and decompression validation without mounting disks on the server. |
| `deleteImage` | Accepts a name and recursively removes image directories; chooses `/PXE` or `/NFSPXE` based on config. | Destructive operation lacks confirmation, path containment, metadata checks, backup integration, and transactional cleanup. |
| `deleteProvisionedPi` | Accepts serial number, recursively removes boot/filesystem trees, removes matching lines from `/etc/exports`, reloads exports. | Must be replaced or explicitly de-scoped in favor of safe lifecycle/restore semantics and metadata-aware deletion. |
| `showInformationAboutPxeServer` | Reads hostname, serial, model, OS, MAC, address, broadcast, gateway, DNS; all network data is from `eth0`. | Useful diagnostic inventory, but must use modern interfaces and avoid assumptions about MAC/output formats. |
| `changeHostname` | Writes arbitrary input directly to `/etc/hostname`. | Validation, privilege boundary, hostname semantics, and rollback are missing. Not a phase-one deployment input. |
| `uninstallPXE` | Disables services, optionally recursively deletes `/PXE` and `/NFSPXE`, removes mount lines using broad `sed`, purges packages, reboots. | Highly destructive and broad; no first-phase equivalent unless designed as an explicit, separately authorized operation. |
| Error/progress handling | Many commands run in the background with `showSpinner`; `$?` often reflects the spinner/background behavior rather than the intended command. Many commands lack `set -e`, traps, structured logs, or rollback. | Go needs synchronous command results, cancellation, typed errors, durable step state, redacted logs, and recovery after interruption. |
| Shell input handling | User values are interpolated into paths, `sed`, SSH commands, generated scripts, `fstab`, exports, and `rm`; quoting is inconsistent. | Command injection, path traversal, malformed config, and accidental deletion are central migration risks. |

## Unsafe and error-prone behavior (evidence)

1. Plaintext credentials are written to `RPi-PXE.conf` and `/etc/fstab`; this directly conflicts with credential non-persistence.
2. The script instructs operators to enable root SSH login and then uses `ssh root@...` for imaging.
3. Remote scripts are assembled in temporary `script.sh` files and executed through shell interpolation.
4. Disk formatting and mounting are performed from operator-provided device input.
5. `chmod -R 777` and NFS `no_root_squash` weaken filesystem and export security.
6. Recursive `rm -R` operations use interpolated names and broad fixed paths without a durable confirmation/rollback transaction.
7. `eth0` is assumed in discovery, image capture, server diagnostics, dnsmasq, and systemd-networkd configuration.
8. The script overwrites system configuration files and deletes matching lines with broad `sed`, risking unrelated configuration loss.
9. Background execution plus `showSpinner` makes failure detection unreliable; service enablement is chained with backgrounding.
10. NFS boot configuration is inconsistent: NAS deployment writes NFS v3 to `cmdline.txt` but NFS v4.1 to `fstab`; non-NAS uses v4.1. Mount targets differ (`/boot` versus `/boot/firmware`).
11. The NAS unmount branch appears to check `/NFSPXE` but invokes `umount /PXE`, indicating a concrete cleanup defect.
12. `deployImage` references `/pxe-root/${SERIAL}/...` in one SSH edit while the active path uses `/NFSPXE` or `/PXE`, indicating a likely nonfunctional path.
13. Discovery assumes a `/24`, only populates ARP through ping, uses fixed OUIs, and does not verify that a responder is a Raspberry Pi through authenticated inspection.
14. Remote detail and imaging operations do not define password handling, host-key verification, timeout, retry, or partial-copy cleanup.
15. Current script behavior is not testable in isolation: filesystem, network, package, service, SSH, and reboot operations are directly embedded in UI functions.

## Compatibility gaps: current Raspberry Pi OS and Raspberry Pi 5

### Evidence-based gaps

- The script assumes `eth0`, while the target explicitly requires enumerating Ethernet and Wi-Fi interfaces.
- It writes legacy systemd-networkd `.netdev` files for a physical interface; this is not a safe generic network configuration model for current Raspberry Pi OS installations.
- It assumes `/boot` in some places and `/boot/firmware` in others. Current Raspberry Pi OS boot layouts must be detected and represented explicitly.
- It expects legacy `ifconfig`, `arp`, fixed OUI output, and `/proc/cpuinfo` fields instead of stable modern APIs/commands.
- It uses a fixed PXE service model without documenting Pi 4/5 boot firmware, EEPROM/network-boot prerequisites, or boot asset requirements.
- It copies a live root filesystem and manipulates boot files without a consistency/quiescence strategy.
- It does not validate 64-bit architecture, Pi model, kernel/firmware compatibility, or GPIO-related packages/configuration.

### Recommendations to validate during design/specification

- Define a compatibility matrix for Raspberry Pi OS release, architecture (`arm64`), Pi 4/Pi 5 model, boot partition location, firmware files, kernel/initramfs, NFS client support, and GPIO stack.
- Treat boot assets as opaque source data where possible; modify only well-defined kernel command-line and mount configuration through parsers, not regex replacement of whole lines.
- Verify Pi 5-specific network boot/firmware prerequisites in an integration environment before promising deployment success.
- Preserve GPIO device-tree overlays, packages, permissions, services, and configuration as part of filesystem/image validation and backup; do not infer GPIO support solely from model detection.

## Proposed system boundaries (recommendations)

```text
cmd/rpi-pxe
  -> internal/tui             Bubble Tea models, screens, masked fields, confirmation
  -> internal/application      use cases, workflow state, conflict policy, rollback plan
  -> internal/domain           devices, images, deployments, backups, identities, network facts
  -> internal/discovery        interface enumeration, LAN candidates, authenticated Pi inspection
  -> internal/images           img/img.xz validation, extraction, staging, content metadata
  -> internal/remote           SSH/remote-sudo adapter with allowlisted operations and redaction
  -> internal/pxe               dnsmasq/TFTP/NFS/client configuration generation and validation
  -> internal/network           DHCP reservation workflow, interface/address derivation, static fallback
  -> internal/storage           already-mounted root validation, path containment, atomic staging
  -> internal/backup            archive creation, verification, retention, restore planning
  -> internal/system            package/service/systemd adapters and command execution interface
  -> internal/monitoring        optional Prometheus integration boundary; no continuous monitoring loop
```

Boundary rules:

- UI MUST not execute shell commands or mutate files directly.
- Domain/application code MUST depend on interfaces, allowing strict TDD with fakes.
- Privileged execution MUST be centralized, typed, allowlisted, logged without secrets, and cancellable.
- Configuration writers MUST render to staging, validate, create backups, and apply atomically where the target supports it.
- Storage code MUST enforce a configured already-mounted path and reject device nodes, mount requests, and path escape.
- Restore code MUST distinguish a new deployment from a full identity-preserving restore and MUST block duplicate identity/IP conflicts before mutation.
- Backup archives MUST include a manifest, checksums, schema/version, server configuration, images, PXE assets, and each deployed client filesystem.

## Required external commands and services (inventory/recommendation)

| Boundary | Likely dependencies | Required treatment |
| --- | --- | --- |
| Package installation | `apt-get`, `dpkg-query` | Allowlisted package operations; no blanket upgrade/dist-upgrade; test through command adapter. |
| Network facts | `ip`, optionally NetworkManager/systemd-resolved APIs | Enumerate all usable Ethernet/Wi-Fi interfaces; derive CIDR, gateway, DNS, and candidate server address. |
| Discovery | `ping`/socket probing, ARP/neighbour data, SSH | Bounded concurrency, cancellation, authenticated Raspberry Pi verification, no fixed `/24` or OUI-only trust. |
| Remote clone | `ssh`, remote `sudo`, `rsync` or streamed archive | Allowlisted remote commands; credentials only in memory; no root login requirement; timeout and cleanup. |
| Image import | `xz`/Go decompression, `file`, partition inspection tools | Validate `.img` and `.img.xz`; do not mount or format local disks. Exact partition tooling remains an unknown. |
| PXE/TFTP | `dnsmasq`, TFTP assets, Raspberry Pi firmware files | ProxyDHCP only; preserve router DHCP; validate generated config and assets. |
| NFS | `nfs-kernel-server`, `rpcbind`, `exportfs` | Generate scoped exports, avoid wildcard/root-squash decisions without policy, verify reload. |
| Services | `systemctl`, systemd timer | Idempotent enable/restart and health checks; backup timer every five days with retention of two verified archives. |
| Archives | `tar`, compression tool or Go archive libraries, checksums | Deterministic manifest and verification before retention/deletion. |
| Monitoring boundary | Prometheus/node exporter ecosystem | TUI configures/deploys; Prometheus owns continuous monitoring and alerts. Integration contract still needs definition. |

## Migration slices (recommendation)

### Slice 0 — Safety and executable foundation

- Create Go module and package skeleton.
- Define domain types, command/system interfaces, redaction rules, path containment, and deterministic config/manifest models.
- Add tests first for validation, secret non-persistence, allowlist rejection, conflict detection, and storage-path refusal of mount/format operations.
- Add a dry-run/inventory mode that has no host mutation.

### Slice 1 — Discovery and image intake

- Enumerate interfaces and derive network facts without assuming `eth0`.
- Discover candidates with bounded probing and authenticated inspection.
- Import and validate `.img`/`.img.xz` into the already-mounted storage path.
- Record image metadata and checksums.

### Slice 2 — Safe server configuration

- Install only required packages.
- Generate/validate dnsmasq ProxyDHCP/TFTP, NFS exports, storage layout, and service units.
- Prefer DHCP reservation workflow; expose advanced local static fallback only after explicit confirmation.
- Apply staged configuration with rollback and service health checks.

### Slice 3 — Clone and deploy a new client

- Clone from a discovered Raspberry Pi using username/password and remote sudo, or select an imported image.
- Collect only device name, base image, discovered target, desired IP, admin credentials, and final confirmation.
- Derive technical network settings and configure server/client automatically.
- Validate Pi 4/5 and arm64 compatibility; preserve GPIO-related content.
- Detect identity/IP conflicts before applying.

### Slice 4 — Backup and restore

- Build verified compressed archives every five days through a systemd timer.
- Retain only two latest verified archives.
- Cover server config, images, PXE assets, and every deployed client filesystem.
- Restore full server or one selected connected Raspberry; full restore preserves identity/network and blocks conflicts.
- Keep archives local and exportable by the user.

### Slice 5 — Lifecycle hardening and observability boundary

- Add safe removal/decommission workflows, audit records, recovery after interruption, and operational diagnostics.
- Define Prometheus-facing metrics/health contract without moving continuous monitoring into the TUI.
- Decide whether and how legacy data can be imported.

## Unknowns and decision gaps

1. Which current Raspberry Pi OS releases are supported, and what exact Pi 4/Pi 5 firmware/EEPROM/network-boot combinations are required?
2. Is the PXE server itself always a Raspberry Pi, and must it also be arm64/current Raspberry Pi OS?
3. What exact boot protocol/assets are expected for Pi 4 and Pi 5: TFTP-only, HTTP-assisted boot, or a specific dnsmasq firmware layout?
4. Which storage path is supplied, how is it identified as already mounted, and what filesystem capacity/performance/ownership constraints apply?
5. What is the allowed remote command set for cloning, and how are SSH host keys established without logging secrets or weakening verification?
6. How should admin credentials be applied to a client: create user, rotate password, SSH keys, sudo policy, or preserve source identity?
7. Does “new deployment can change identity/IP” mean hostname, machine-id, SSH host keys, client serial mapping, IP reservation, or all of these? Define each identity field.
8. What constitutes “full restore” for server and client: exact filesystem bytes, package state, bootloader/EEPROM state, secrets, network identity, and service state?
9. Which files/configuration are authoritative for GPIO on the supported OS releases, and what acceptance test proves GPIO remains functional?
10. Should legacy `/PXE`, `/NFSPXE`, directory images, `RPi-PXE.conf`, and `/etc/exports` be imported, migrated in place, or left untouched?
11. What are the required NFS protocol/version and boot mount paths for Pi 4 versus Pi 5/current Raspberry Pi OS?
12. How should DHCP reservation be requested/configured when the router vendor/API is unknown? Is manual reservation guidance acceptable for phase one?
13. What local static fallback mechanism is acceptable, and how is network disruption prevented?
14. What archive compression format, encryption expectation, maximum size, and verification policy are required for user export?
15. Is a restart/reboot ever permitted during installation, and how does the operator recover if a service or network change fails?
16. What Prometheus integration is in scope: textfile metrics, exporter configuration, service discovery, or only documented health endpoints?

## Explicit phase-one non-goals

- Formatting any disk, partition, or filesystem.
- Mounting or unmounting disks or network shares automatically.
- Replacing the router as DHCP authority or running a full DHCP server.
- Assuming `eth0`, a single interface, a `/24`, or a fixed Raspberry Pi OUI list.
- Supporting every Raspberry Pi model; initial clients are Pi 4 and Pi 5 only.
- Supporting non-64-bit Raspberry Pi OS in the first phase.
- Enabling root SSH login or persisting passwords/credentials.
- Reproducing the legacy Samba/NAS credential flow or plaintext `fstab` secrets.
- Continuous monitoring, alerting, or Prometheus server implementation inside the TUI.
- Arbitrary shell execution, unrestricted sudo, or user-supplied command strings.
- Mandatory OS-wide upgrades, destructive uninstall, broad package purges, or automatic reboot as part of the first safe installation path.
- A promise of transparent migration for legacy directory images/configuration until compatibility/import rules are defined.
- Git initialization or Git-based delivery mechanics.
- Production-grade support for unknown Pi boot firmware/network-boot combinations before the compatibility matrix and integration tests exist.

## Recommended next SDD phase inputs

The proposal/specification should turn the above into a small first slice with explicit acceptance scenarios for: interface discovery; storage-path validation; masked credential lifecycle; command allowlisting; image import validation; DHCP-reservation-first network setup; ProxyDHCP/TFTP configuration; Pi 4/Pi 5 arm64 compatibility; GPIO preservation; identity/IP conflict blocking; and dry-run/rollback behavior. The design should then select concrete package boundaries and sequence diagrams for installation, clone/import deployment, and restore.

## Risks

- **Critical:** PXE/network boot behavior for Pi 5 and current Raspberry Pi OS is not yet established by repository evidence; premature implementation could produce a non-booting client.
- **High:** Remote cloning and privileged configuration cross security boundaries; insufficiently narrow command and path policies can recreate the legacy vulnerabilities.
- **High:** Full filesystem backup/restore and identity preservation can conflict with live services, machine identity, SSH keys, and network reservations.
- **High:** Replacing system network/dnsmasq/NFS configuration can disconnect the server or interfere with the router; staged apply and rollback are mandatory.
- **Medium:** Existing legacy installations may contain data in multiple roots (`/PXE` and `/NFSPXE`) and formats that are not safely inferable.
- **Medium:** No Go module or tests exist; strict TDD requires foundational test seams before operational adapters.

## Artifact notes

- This is exploration only; no application code, Go module, tests, or Git metadata were created.
- Source evidence is labeled separately from recommendations and unknowns so later proposal/spec phases can make explicit product decisions.
