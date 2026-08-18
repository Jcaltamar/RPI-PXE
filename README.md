# RPI-PXE

> [!WARNING]
> **v0.1.0-alpha.2 is an experimental, non-operational prerelease.** The current Go + Bubble Tea application provides only a non-mutating safety foundation with `inventory` and `dry-run` workflows. It does **not** install or configure PXE infrastructure, deploy Raspberry Pis, or validate Pi 4, Pi 5, or GPIO operation.

## Quick install

On a Linux amd64/x86_64 or arm64/aarch64 PXE server:

```sh
curl -fsSL https://raw.githubusercontent.com/Jcaltamar/RPI-PXE/main/scripts/install.sh | bash
```

The controller runs on the PXE server, so the installer selects a binary for the server's architecture: `rpi-pxe_linux_amd64` on amd64/x86_64 or `rpi-pxe_linux_arm64` on arm64/aarch64. Raspberry Pi clients remain arm64 targets; their architecture does not determine which controller binary is installed. This prerelease does not yet provide operational PXE provisioning.

The installer downloads the `v0.1.0-alpha.2` release binary, verifies the selected asset against the release's `SHA256SUMS`, and installs it as `/usr/local/bin/rpi-pxe`. It uses `sudo` only when the destination is not writable. To select another release or destination:

```sh
RPI_PXE_VERSION=v0.1.0-alpha.2 RPI_PXE_INSTALL_DIR="$HOME/.local/bin" \
  sh scripts/install.sh
```

### Requirements

- A Linux PXE server on amd64 (`x86_64` or `amd64`) or arm64 (`aarch64` or `arm64`)
- `curl` and `sha256sum`
- Permission to write to `/usr/local/bin`, or `sudo` access when needed

## What works today

These are the only supported commands in this prerelease:

```sh
rpi-pxe inventory
rpi-pxe dry-run
```

Both belong to the non-mutating Slice 0 foundation. They do not change packages, services, network configuration, storage, images, or Raspberry Pis. The inventory path is currently a foundation workflow, not validated hardware discovery.

## What is not available

This alpha does **not**:

- install or configure PXE, dnsmasq, TFTP, NFS, DHCP, or systemd services;
- discover, provision, configure, or deploy Raspberry Pi clients;
- clone a Raspberry Pi or import `.img`/`.img.xz` images;
- create, schedule, verify, restore, or manage backups;
- modify host networking, storage, packages, services, or boot files;
- provide validated Pi 4, Pi 5, firmware, network-boot, or GPIO support;
- provide a production-ready migration from the legacy Bash workflow.

Requests for operational capabilities fail closed rather than mutating the host.

## Architecture and safety

The application separates Bubble Tea presentation, application workflows, domain rules, and external-effect adapters. Interfaces around host effects keep the current foundation deterministic and testable while later operational work remains disabled.

Safety principles:

- plan and preview effects before any future mutation;
- keep privileged operations typed and narrowly allowlisted;
- keep credentials ephemeral and out of logs and persisted artifacts;
- contain filesystem paths beneath an approved storage root;
- stage, validate, and apply atomically where future operations permit;
- fail closed on unknown compatibility, identity conflicts, and unsupported actions;
- require physical evidence before claiming Pi, network-boot, or GPIO compatibility.

## Development

A Go toolchain compatible with the version declared in [`go.mod`](go.mod) is required. Run focused tests for the package you change:

```sh
go test ./internal/domain
go test ./internal/application
go test ./internal/tui
go test ./cmd/rpi-pxe
```

Check the release installer without executing it:

```sh
sh -n scripts/install.sh
```

## Roadmap and specifications

The planned product is broader than this prerelease. Its scope and safety gates are documented in OpenSpec:

- [Modernization proposal](openspec/changes/modernize-rpi-pxe-go-tui/proposal.md)
- [Architecture design](openspec/changes/modernize-rpi-pxe-go-tui/design.md)
- [Implementation tasks](openspec/changes/modernize-rpi-pxe-go-tui/tasks.md)
- [Safety foundation specification](openspec/changes/modernize-rpi-pxe-go-tui/specs/safety-foundation/spec.md)
- [Phase-one operations specification](openspec/changes/modernize-rpi-pxe-go-tui/specs/phase-one-operations/spec.md)

These documents describe planned capabilities; they do not make those capabilities available in `v0.1.0-alpha.2`.

## License status

This repository currently has no standalone license file. The retained legacy `RPi-PXE.sh` header states that non-commercial use is free of charge and that commercial use requires contacting its original author for licensing fees. Do not assume broader reuse or redistribution rights for that legacy code; obtain legal clarification before use beyond those stated terms.
