## ADDED Requirements

### Requirement: Explicit boot profile for PXE-only firmware

The system SHALL provide an explicit Smee boot profile,
`pxe-chainload-http`, for machines whose NIC firmware supports PXE but does not
support native firmware HTTP boot.

#### Scenario: Default behavior remains unchanged until the profile is enabled

- GIVEN an existing deployment does not set the new boot profile
- WHEN Smee starts
- THEN Smee SHALL preserve the current boot behavior and compatibility defaults

#### Scenario: PXE-only firmware can opt into the explicit boot profile

- GIVEN an operator enables `pxe-chainload-http`
- WHEN a machine with PXE-capable but non-HTTP firmware begins network boot
- THEN Smee SHALL treat the machine as a two-stage PXE -> iPXE -> HTTP client

## MODIFIED Requirements

### Requirement: Two-stage network boot delivery

The system SHALL support a two-stage network boot flow in which machines obtain
an iPXE binary first and then use iPXE to continue booting with an iPXE script.
When `pxe-chainload-http` is enabled, the system SHALL make that path explicit
for PXE-capable machines whose firmware does not support native HTTP boot.

#### Scenario: PXE-only firmware receives TFTP first and HTTP second

- GIVEN `pxe-chainload-http` is enabled
- AND a machine's NIC firmware supports PXE but not native firmware HTTP boot
- WHEN the machine sends its initial firmware PXE DHCP request
- THEN Smee SHALL return a TFTP-served iPXE binary as the first-stage boot
  artifact

- GIVEN `pxe-chainload-http` is enabled
- AND the same machine has chainloaded into iPXE
- WHEN the machine sends its follow-up DHCP request as an iPXE client
- THEN Smee SHALL return the HTTP URL for `auto.ipxe`
- AND the iPXE script SHALL continue provisioning over HTTP

#### Scenario: Explicit backend boot settings still take precedence

- GIVEN a matching backend record explicitly defines `BootFileName` or
  `TFTPServerName`
- WHEN Smee builds the DHCP response
- THEN Smee SHALL preserve the explicit backend boot settings instead of
  replacing them with boot-profile defaults
