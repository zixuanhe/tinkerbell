# Tinkerbell

## Summary

Tinkerbell is a bare metal provisioning engine. This OpenSpec workspace captures
stable, user-visible behavior for Smee-driven network booting and records planned
changes before implementation.

## Scope

Describe the committed behavior of Smee DHCP, TFTP, and iPXE boot orchestration.
Keep capability specs concise and record future behavior changes under
`openspec/changes/`.

## Source Artifacts

- `README.md`
- `docs/technical/DHCP_BOOT_MODES.md`
- `docs/technical/PORTS_AND_ENDPOINTS.md`
- `smee/smee.go`
- `smee/internal/dhcp/`
- `smee/internal/ipxe/script/`

## Capability Map

- `smee-netboot`: DHCP boot mode selection, iPXE binary delivery, and iPXE
  script handoff for network-booting machines
