# Enforce The iPXE Route

This document describes how to force Smee to use the staged iPXE route instead of relying on native firmware HTTP boot behavior.

## When To Enforce The iPXE Route

Use the iPXE route when:

- the NIC firmware supports PXE but does not support native HTTP boot
- the firmware advertises inconsistent or unreliable HTTP boot behavior
- you want one consistent boot path across a mixed fleet
- you want firmware to do only the first PXE step and let iPXE handle HTTP afterward

## What "Enforce iPXE Route" Means

In this repo, enforcing the iPXE route means configuring Smee to use the `pxe-chainload-http` boot profile.

With that profile:

- a PXE firmware client gets a first-stage iPXE binary such as `ipxe.efi`
- after iPXE starts and sends the next DHCP request with user class `Tinkerbell` or `iPXE`, Smee returns the HTTP script URL

This gives a staged path:

1. PXE firmware
2. iPXE binary
3. HTTP `auto.ipxe`
4. later boot assets over HTTP

## Configure Smee

Start Smee with:

```bash
--dhcp-boot-profile pxe-chainload-http
```

If you run the Tinkerbell binary directly, the command shape is:

```bash
tinkerbell <subcommand> --dhcp-boot-profile pxe-chainload-http
```

If you are using environment or deployment manifests, set the equivalent flag in the Smee startup arguments for the Tinkerbell deployment.

## Expected Behavior After Enabling

### PXE-only firmware

- first DHCP exchange gets `ipxe.efi` or another configured iPXE binary
- firmware downloads that binary through PXE/TFTP
- chainloaded iPXE sends the next DHCP request
- Smee returns the HTTP script URL

### Native HTTP firmware

In the current implementation, Smee still preserves direct HTTP boot for clients that explicitly identify as `HTTPClient`. The staged profile mainly changes the path for PXE firmware that does not have native HTTP.

So this profile enforces the iPXE route for PXE firmware clients, but does not intentionally downgrade working native `HTTPClient` firmware into PXE first.

## How To Verify

Capture DHCP traffic and inspect option 60:

- `PXEClient...` clients should receive a first-stage iPXE binary
- `HTTPClient...` clients can still receive a direct HTTP boot artifact

See [detect-dhcp-option-60.md](/Users/hezi/.codex/worktrees/3e0b/tinkerbell/user-manual/detect-dhcp-option-60.md#L1) for capture and decode commands.

You can also use the workflow diagrams in [pxe-http-support-workflows.md](/Users/hezi/.codex/worktrees/3e0b/tinkerbell/user-manual/pxe-http-support-workflows.md#L1).

## Important Limitation

If the goal is to force every machine, including native `HTTPClient` firmware, through iPXE first, that is not what the current code does.

Current behavior is:

- `PXEClient` -> staged iPXE route under `pxe-chainload-http`
- `HTTPClient` -> direct HTTP route remains allowed

That behavior is implemented in [dhcp.go](/Users/hezi/.codex/worktrees/3e0b/tinkerbell/smee/internal/dhcp/dhcp.go#L358).
