# Compatibility evidence record v1

Use one sanitized record per gate and exact candidate environment. This schema is review metadata, never a credentials or private-log container.

## Required fields

| Field | Rule |
| --- | --- |
| `schema_version` | Must be `1`. |
| `gate` | One of firmware, boot, NFS, GPIO, backup, restore, configuration-validation, cold-boot, or health. |
| `source_url` | Authoritative upstream prerequisite URL. |
| `tool_version` | Tool and version used to produce the evidence. |
| `environment_id` | Exact candidate plus captured board/OS/architecture/firmware identity. |
| `artifact_reference` | Sanitized digest/reference beginning `sha256:`; no raw logs. |
| `result` | `passed` only for approved evidence. |
| `timestamp` | RFC 3339 UTC timestamp. |
| `approval` | Reviewer or approval reference. |

## Review checklist

- [ ] Upstream reference was retrieved and its relevant prerequisite was reviewed.
- [ ] Exact board, OS release, architecture, EEPROM/firmware, boot assets/layout, kernel/initramfs/cmdline/mount, and NFS version were captured.
- [ ] Generated ProxyDHCP/TFTP, NFS export, and client boot fixtures validated deterministically.
- [ ] Exact-environment cold boot, post-boot health, observable GPIO acceptance, backup, and restore evidence are attached.
- [ ] No credentials, private keys, private addresses, or raw private logs are present.
- [ ] Contradictory, missing, or unverifiable evidence leaves the candidate experimental or unsupported.
