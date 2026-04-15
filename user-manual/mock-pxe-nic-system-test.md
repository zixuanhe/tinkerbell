# Mock PXE NIC System Test

This test emulates two firmware behaviors against Smee's DHCP reservation handler:

1. A NIC whose firmware supports native HTTP boot
2. A NIC whose firmware supports PXE but does not support native HTTP boot

The emulation is packet-level. It constructs DHCP requests with the same option 60, 77, 93, 94, and 97 combinations that real firmware and chainloaded iPXE use, then sends them through the live Smee handler.

## What The Mock Verifies

### Native HTTP firmware

- the emulated NIC identifies itself as `HTTPClient`
- Smee returns an HTTP iPXE binary URL in the first DHCP exchange
- the firmware can continue over HTTP immediately

### PXE-only firmware

- the emulated NIC identifies itself as `PXEClient`
- with `pxe-chainload-http`, Smee returns a first-stage iPXE binary such as `ipxe.efi`
- after that binary runs and re-DHCPs with user class `Tinkerbell`, Smee returns the HTTP `auto.ipxe` URL

Without the `pxe-chainload-http` profile, a PXE-only NIC could not fetch an HTTP URL directly from firmware because the native PXE ROM only understands PXE/TFTP semantics. After the change, Smee gives that firmware a PXE-compatible first-stage binary and only switches to HTTP after iPXE is running.

## Test Location

The mock NIC system test lives at [smee/internal/dhcp/handler/reservation/mock_pxe_nic_test.go](/Users/hezi/.codex/worktrees/3e0b/tinkerbell/smee/internal/dhcp/handler/reservation/mock_pxe_nic_test.go).

## Run

```bash
go test -v ./smee/internal/dhcp/handler/reservation -run TestMockPXENICBootProfiles
```

In Orb:

```bash
orb bash -lc 'export PATH=/opt/go1.25.7/bin:$PATH; go test -v ./smee/internal/dhcp/handler/reservation -run TestMockPXENICBootProfiles'
```
