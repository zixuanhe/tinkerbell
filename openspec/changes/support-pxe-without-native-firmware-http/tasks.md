# Tasks

- [ ] Add a Smee boot-profile config field and matching CLI flag with current
      behavior as the default
- [ ] Refactor DHCP netboot stage selection so `pxe-chainload-http` explicitly
      returns TFTP iPXE first and HTTP script second
- [ ] Preserve existing precedence for explicit backend bootfile/TFTP settings
      and Hardware-level `IPXEBinary` / `IPXEScriptURL` overrides
- [ ] Add stage-aware logging for selected profile, detected stage, chosen
      bootfile, and next server
- [ ] Add tests for firmware PXE clients, iPXE clients, architecture mapping,
      compatibility defaults, and backend override precedence
- [ ] Update technical docs and help text to explain why PXE-only firmware did
      not work reliably before and why `pxe-chainload-http` works after the
      change
