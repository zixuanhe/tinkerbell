Yes. Here is a practical proposal.

Today, Smee already has most of the primitives needed for PXE-only NICs: it can act as DHCP or ProxyDHCP, it serves iPXE binaries over TFTP, and it serves iPXE binaries and scripts over HTTP. Its documented “existing DHCP” flow is a two-step chainload: first hand out an iPXE binary such as ipxe.efi, then—when DHCP option 77 indicates the client is now iPXE—hand out auto.ipxe over HTTP. Smee’s README also states that TFTP is for serving iPXE binaries, while HTTP serves iPXE binaries and iPXE scripts.  ￼

That means the real enhancement is not “make Smee support PXE,” because it already does. The gap is to make Smee explicitly support and optimize the case where a machine has a PXE-capable NIC but cannot perform native firmware HTTP boot, and to do so in a way that is easier to configure and more reliable across mixed BIOS/UEFI fleets.  ￼

Proposal: add a first-class “PXE-only chainload mode”

Goal

Add a mode in Smee that treats “PXE available, firmware HTTP boot unavailable” as a first-class boot profile:
	1.	Stage 1: NIC PXE downloads an iPXE binary via TFTP.
	2.	Stage 2: iPXE takes over and fetches the script, kernel, and initrd via HTTP.
	3.	Fallbacks: If HTTP from iPXE fails, provide controlled fallback behavior instead of silent boot failure.

This keeps TFTP only in the tiny first-stage path, where PXE NICs are strongest, and uses HTTP only after iPXE is running, where HTTP support is much more consistent.

What to add

1. Boot profile abstraction

Introduce an explicit boot profile setting, for example:
	•	firmware-httpboot
	•	pxe-chainload-http
	•	pxe-chainload-tftp
	•	auto

In auto, Smee would inspect architecture and boot context, then choose the proper first-stage artifact and second-stage transport.

Why this helps: today the docs describe the two-step behavior, but it is assembled implicitly through DHCP logic and flags. A named boot profile would make “PXE-only NIC” support obvious and operable. The current docs already distinguish DHCP modes and the two-step handoff with option 77, so this fits the existing model.  ￼

2. First-stage binary selection by platform

Add configurable first-stage artifacts per client type:
	•	BIOS x86: undionly.kpxe or equivalent iPXE binary
	•	UEFI x86_64: ipxe.efi or snponly.efi
	•	UEFI ARM64: ipxe-arm64.efi or equivalent

Smee should pick the artifact using DHCP client architecture information and expose override hooks.

Why this matters: in practice, PXE compatibility is often less about “does PXE work” and more about “which first-stage binary works with this NIC/firmware.” Making that selection native in Smee reduces per-site custom DHCP logic.

3. Native two-stage DHCP templates inside Smee

Bake the current documented flow directly into Smee as a built-in behavior:
	•	If the request is from firmware PXE, return a TFTP boot filename for the appropriate iPXE binary.
	•	If the request is from iPXE, return the script URL for auto.ipxe.

The docs already describe the exact option-77 split with Tinkerbell user class. Smee should own that logic directly and expose it as a supported mode rather than expecting operators to reconstruct it in external DHCP templates.  ￼

4. Per-host or per-class transport policy

Add transport policy at the Hardware level or via labels/classes:
	•	boot.transport.first-stage = tftp
	•	boot.transport.second-stage = http
	•	optional fallback: boot.transport.second-stage-fallback = tftp

This lets operators mark problematic NICs or old servers as PXE-only without affecting newer systems.

5. HTTP failure fallback from iPXE

Provide a fallback path when iPXE starts but HTTP fetches fail:
	•	serve a minimal rescue script via TFTP
	•	emit clearer syslog with machine identity, stage, and error
	•	optionally fall back to a TFTP-served script for just the control path

This should be used sparingly, because TFTP is still poor for large artifacts, but it is valuable for recovery and diagnostics.

6. Better observability by boot stage

Add stage-aware logging and metrics:
	•	DHCP offer sent for PXE firmware
	•	TFTP first-stage binary downloaded
	•	iPXE detected via option 77
	•	auto.ipxe served
	•	kernel/initrd fetch started
	•	error class: DHCP, TFTP, HTTP, script, or kernel handoff

Smee already includes a syslog receiver, so enriching boot-stage telemetry fits its current service model.  ￼

Suggested user-facing behavior

A clean default for old hardware would look like this:
	•	boot-profile=pxe-chainload-http
	•	Smee serves first-stage iPXE binary via TFTP
	•	once iPXE is running, Smee serves auto.ipxe over HTTP
	•	HookOS kernel and initrd continue over HTTP
	•	if auto.ipxe fetch fails, Smee can optionally provide a tiny fallback script path for diagnostics

This aligns with Smee’s documented split where TFTP serves iPXE binaries and HTTP serves the iPXE script and later artifacts.  ￼

API and config sketch

Something like:

boot:
  profile: pxe-chainload-http
  first_stage:
    bios_x86: undionly.kpxe
    uefi_x86_64: ipxe.efi
    uefi_arm64: ipxe-arm64.efi
    transport: tftp
  second_stage:
    script: auto.ipxe
    transport: http
    fallback_transport: tftp
  detection:
    use_dhcp_option_93: true
    use_dhcp_option_77: true

And optionally per-machine overrides:

metadata:
  boot-profile: pxe-chainload-http
  first-stage-binary: snponly.efi

Implementation plan

Phase 1: configuration and packaging

Add boot-profile flags and config fields.
Bundle a supported set of iPXE binaries with explicit architecture mapping.
Keep current behavior as default for compatibility.

Phase 2: DHCP decision engine

Centralize first-stage versus second-stage decision logic in one place.
Use DHCP option 77 for iPXE detection, matching the current documented behavior.  ￼

Phase 3: fallback and diagnostics

Add structured boot-stage logs and metrics.
Add optional TFTP fallback for script delivery.

Phase 4: docs and migration

Document three canonical modes:
	•	native firmware HTTP boot
	•	PXE-to-iPXE-to-HTTP
	•	external DHCP plus Smee TFTP/HTTP

That last mode is already part of the docs, so the migration path is straightforward.  ￼

Why this is the right enhancement

It avoids trying to make old NIC firmware do something it cannot do. Instead, it leans into the path Smee already supports well:
	•	PXE firmware does the tiny, simple TFTP boot it already knows.
	•	iPXE then upgrades the session into HTTP for the real provisioning flow.

That is lower risk than trying to force native firmware HTTP boot across mixed hardware, and it matches Smee’s current architecture of DHCP plus TFTP for iPXE binaries plus HTTP for scripts and later payloads.  ￼

One important note

The standalone tinkerbell/smee repo is deprecated and says its functionality has moved into the main tinkerbell/tinkerbell repository, so I would target the enhancement there rather than as a new long-lived feature branch in the archived repo.  ￼

Recommended final shape

I would propose this to the maintainers as:

“Add first-class PXE chainload boot profiles to Smee/Tinkerbell so operators can support NICs that provide PXE but lack native firmware HTTP boot, using TFTP only for first-stage iPXE and HTTP for all later artifacts, with per-host transport policy and stage-aware observability.”

If you want, I can turn this into a GitHub-ready design doc with problem statement, goals, non-goals, config examples, and acceptance criteria.
