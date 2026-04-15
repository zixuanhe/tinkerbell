# Proposal: Support PXE Without Native Firmware HTTP

## Why

Smee already contains the low-level pieces for PXE -> iPXE -> HTTP boot, but it
does not expose the "PXE-capable NIC, no native firmware HTTP boot" case as a
first-class supported mode.

For this hardware class, the NIC firmware can boot a first-stage artifact over
PXE/TFTP but cannot fetch an HTTP boot artifact directly in firmware. Today,
operators must reconstruct the correct chainload behavior from DHCP logic,
architecture mapping, and existing TFTP/HTTP endpoints. That makes the behavior
implicit, deployment-specific, and hard to reason about.

This change makes that boot path explicit and operable.

## What Changes

- add an explicit Smee boot profile for PXE-only firmware: `pxe-chainload-http`
- keep existing behavior as the default until the new profile is explicitly
  enabled
- centralize DHCP stage selection so firmware PXE clients receive a TFTP-served
  iPXE binary and iPXE clients receive the HTTP iPXE script URL
- document why PXE-only, non-HTTP firmware was not reliably supported before
  and why the new profile works
- add focused tests and logging for the two-stage path

## Impact

- operators gain a named, documented way to support older or limited NIC
  firmware
- existing deployments are unchanged unless they opt into the new boot profile
- the change affects Smee config/CLI, DHCP netboot logic, and technical docs
