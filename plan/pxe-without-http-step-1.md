# Step 1: Add a Boot-Profile Configuration Surface

## Goal

Introduce an explicit Smee boot profile for machines whose NIC firmware supports PXE but does not support native firmware HTTP boot.

This step turns the existing implicit PXE -> iPXE -> HTTP path into a named, operator-selectable mode.

## Problem Before This Change

Today, Smee already contains the low-level pieces required for this boot flow:
- DHCP logic can distinguish firmware PXE clients from iPXE clients
- TFTP can serve first-stage iPXE binaries
- HTTP can serve `auto.ipxe` and later boot artifacts
- architecture mapping already selects different iPXE binaries for different client types

However, for a NIC that supports PXE but not native firmware HTTP boot, the system does not expose that hardware profile as an explicit supported mode.

### Why this hardware did not work reliably before

A PXE-only NIC can do this:
- boot a first-stage artifact via PXE/TFTP

A PXE-only NIC cannot do this:
- fetch an HTTP boot artifact directly in firmware

Without this change, Smee does not provide a single boot-profile setting that explicitly says:

"Use PXE/TFTP for the firmware stage, then chainload into iPXE, then switch to HTTP for the rest of the boot."

Instead, that behavior is assembled indirectly from:
- DHCP option handling
- user-class loop-break behavior
- architecture-to-binary mapping
- existing TFTP and HTTP endpoints
- operator-supplied settings

Because of that, support for "PXE yes, firmware HTTP no" is incidental rather than contractual. It may work in some deployments when all implicit pieces line up, but it is not a clear, named, reliable operating mode.

## Behavior After This Change

Add a named boot profile: `pxe-chainload-http`.

When this profile is enabled, Smee intentionally handles PXE-only, non-HTTP NICs in two stages:

1. Firmware PXE stage:
   - the NIC receives an iPXE binary over TFTP
   - this uses the firmware capability the NIC already supports

2. iPXE stage:
   - once iPXE is running, DHCP identifies the client as iPXE
   - Smee returns the HTTP URL for the iPXE script
   - the script then fetches kernel and initrd over HTTP

### Why the same hardware works after the change

After the change, the NIC firmware is only responsible for PXE/TFTP, which it supports.

HTTP is not attempted until after iPXE has taken over networking.

That is the key behavioral difference:
- before: the PXE-only, non-HTTP case was not an explicit supported mode, so correct stage selection depended on implicit behavior and operator reconstruction
- after: the PXE-only, non-HTTP case is an explicit supported mode with intentional first-stage TFTP and second-stage HTTP

## Required Changes

### Config surface

Add a new Smee boot-profile field to configuration.

Initial v1 supported values:
- default existing behavior
- `pxe-chainload-http`

Do not add additional profile values in this step unless they are fully implemented and documented.

### CLI surface

Add a matching CLI flag in the Smee flag set to select the boot profile.

The new flag must:
- default to current behavior
- require explicit opt-in for `pxe-chainload-http`

### Compatibility

Keep all existing DHCP and iPXE flags valid.
Do not change existing deployment behavior unless the new profile is explicitly set.

### Scope limits for this step

Do not include in this step:
- per-machine transport policy
- Hardware CRD schema changes
- HTTP-to-TFTP fallback logic
- new APIs or endpoints

## Acceptance Criteria

- Smee configuration has a new boot-profile setting
- Smee CLI has a matching boot-profile flag
- Existing deployments behave exactly as before when the profile is not set
- `pxe-chainload-http` is documented as the explicit mode for NICs that support PXE but not native firmware HTTP boot
- The documentation explicitly states:
  - why this hardware profile was not reliably supported before
  - why it works after the change
  - that the first stage is TFTP/PXE and the second stage is HTTP via iPXE
