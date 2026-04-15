# smee-netboot Specification

## Purpose

Define the stable, user-visible behavior of Smee when it provides DHCP boot
information, iPXE binaries, and iPXE scripts for network-booting machines.

## Requirements

### Requirement: DHCP boot modes

The system SHALL support `reservation`, `proxy`, and `auto-proxy` DHCP boot
modes for network booting, plus a fully disabled DHCP mode.

#### Scenario: Reservation mode provides IP configuration and boot information

- GIVEN Smee runs with `--dhcp-mode=reservation`
- WHEN a machine with a matching Hardware record requests DHCP boot information
- THEN Smee SHALL return the machine's reserved IP configuration
- AND Smee SHALL include next boot information when netboot options are enabled

#### Scenario: Proxy mode supplements an external DHCP server

- GIVEN Smee runs with `--dhcp-mode=proxy`
- WHEN a machine with a matching Hardware record requests DHCP boot information
- THEN Smee SHALL return next boot information without assigning the machine an
  IP address

#### Scenario: Auto-proxy mode serves next boot info without requiring Hardware

- GIVEN Smee runs with `--dhcp-mode=auto-proxy`
- WHEN a PXE-enabled machine requests DHCP boot information
- THEN Smee SHALL provide next boot information without acting as the machine's
  IP address server

### Requirement: Two-stage network boot delivery

The system SHALL support a two-stage network boot flow in which machines obtain
an iPXE binary first and then use iPXE to continue booting with an iPXE script.

#### Scenario: First-stage iPXE binaries are served over TFTP

- GIVEN Smee has TFTP enabled
- WHEN a PXE-booting machine requests its first-stage boot artifact
- THEN Smee SHALL serve an architecture-appropriate iPXE binary from the TFTP
  service

#### Scenario: iPXE scripts are served over HTTP

- GIVEN Smee has the iPXE script service enabled
- WHEN a booting machine requests `auto.ipxe`
- THEN Smee SHALL serve the iPXE script over the consolidated HTTP service
- AND the script SHALL continue provisioning with later boot artifacts over HTTP

### Requirement: Architecture-specific iPXE binary selection

The system SHALL select the iPXE binary according to DHCP client architecture,
subject to configured architecture mapping overrides and Hardware-level iPXE
binary overrides.

#### Scenario: Default architecture mapping chooses the first-stage binary

- GIVEN a PXE client sends a supported DHCP architecture type
- WHEN Smee determines the first-stage boot artifact
- THEN Smee SHALL choose the iPXE binary mapped to that architecture

#### Scenario: Hardware-specific binary override takes precedence

- GIVEN a matching Hardware record defines a specific iPXE binary
- WHEN Smee determines the first-stage boot artifact
- THEN Smee SHALL use the Hardware-defined iPXE binary instead of the default
  architecture mapping
