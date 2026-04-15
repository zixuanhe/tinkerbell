# Design: Support PXE Without Native Firmware HTTP

## Summary

Introduce a new explicit Smee boot profile, `pxe-chainload-http`, for machines
whose NIC firmware supports PXE but does not support native firmware HTTP boot.
The profile is opt-in and leaves current behavior unchanged by default.

## Before and After

Before this change, Smee already has DHCP logic, TFTP-served iPXE binaries, and
HTTP-served iPXE scripts. A PXE-only NIC can boot the first-stage artifact over
TFTP, but it cannot fetch an HTTP boot artifact directly in firmware. Because
Smee does not expose that hardware class as an explicit boot mode, operators
must reconstruct the desired PXE -> iPXE -> HTTP handoff from existing behavior.

After this change, `pxe-chainload-http` makes the path explicit:

1. firmware PXE client receives an iPXE binary over TFTP
2. once iPXE is running, the next DHCP exchange identifies the client as iPXE
3. the iPXE client receives the HTTP URL for `auto.ipxe`
4. iPXE continues loading later artifacts over HTTP

The same hardware works after the change because the NIC firmware only performs
PXE/TFTP, which it supports, and HTTP is deferred until iPXE takes over.

## Decisions

- v1 adds only the explicit boot-profile surface and DHCP stage-selection
  behavior
- current behavior remains the default for compatibility
- no new Hardware CRD fields are added in v1
- no HTTP-to-TFTP fallback path is added in v1
- existing architecture mapping and Hardware-level iPXE overrides continue to be
  the source of truth for first-stage binary selection

## Implementation Notes

- add the boot profile to Smee config and CLI
- drive DHCP stage selection from the boot profile in reservation/proxy netboot
  logic instead of leaving the path implicit
- continue using DHCP option 77 / user-class context and DHCP option 93 /
  architecture mapping for stage and binary selection
- keep explicit backend `BootFileName` / `TFTPServerName` values ahead of the
  new profile logic
