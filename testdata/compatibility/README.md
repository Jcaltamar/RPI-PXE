# Compatibility evidence candidates

These are **experimental fixture candidates**, not production support declarations. They model Pi 4 and Pi 5 with current 64-bit Raspberry Pi OS and deliberately keep EEPROM/firmware, boot layout, NFS behavior, GPIO acceptance, cold boot, and restore evidence unresolved.

## Candidate matrix

| ID | Candidate | Status | Unresolved physical evidence |
| --- | --- | --- | --- |
| `pi4-current-arm64` | Raspberry Pi 4 Model B + Raspberry Pi OS (64-bit), Debian Trixie | experimental | EEPROM/firmware, cold boot, NFS mount, GPIO, backup/restore |
| `pi5-current-arm64` | Raspberry Pi 5 + Raspberry Pi OS (64-bit), Debian Trixie | experimental | EEPROM/firmware, boot assets/layout, cold boot, NFS mount, GPIO, backup/restore |

The fixtures contain only parser/renderer inputs. The ProxyDHCP/TFTP, NFS export, client boot, and GPIO strings are test data, not generated host configuration and are not evidence of physical compatibility.

## Authoritative source retrieval

| Source | Retrieved | Result used |
| --- | --- | --- |
| <https://www.raspberrypi.com/software/operating-systems/> | 2026-08-18T21:37:19Z | The official download page identifies Raspberry Pi OS (64-bit) and describes it as a Debian Trixie port. |
| <https://www.raspberrypi.com/documentation/computers/raspberry-pi.html> | 2026-08-18T21:37:19Z | Official prerequisite reference retained; automated retrieval returned HTTP 403, so no network-boot fact was inferred. |
| <https://www.raspberrypi.com/documentation/computers/configuration.html> | 2026-08-18T21:37:19Z | Official prerequisite reference retained; automated retrieval returned HTTP 403, so no EEPROM, boot, NFS, or GPIO fact was inferred. |

A lab record must capture exact board revision, `/etc/os-release`, `uname -m`, EEPROM/firmware version, selected boot assets/protocol, boot partition/layout, kernel/initramfs/cmdline/mount observations, NFS protocol/version, and declared GPIO profile before a candidate can advance.
