# Detect And Decode DHCP Option 60

This document describes how to detect DHCP option 60 on a system and how to decode its value to understand whether a booting NIC is advertising itself as `HTTPClient` or `PXEClient`.

## What Option 60 Means

DHCP option 60 is the vendor class identifier.

In this workflow it is typically used like this:

- `HTTPClient:Arch:00016:UNDI:003001`
  - firmware is advertising native HTTP boot support
- `PXEClient:Arch:00009:UNDI:003001`
  - firmware is advertising classic PXE boot

Smee uses this field together with the DHCP architecture information to decide whether to return:

- a direct HTTP boot artifact, or
- a first-stage iPXE binary for PXE chainload

## Method 1: Use `tcpdump`

Capture DHCP traffic on the provisioning interface:

```bash
sudo tcpdump -i <iface> -vvv -s0 -n 'udp port 67 or udp port 68'
```

Example:

```bash
sudo tcpdump -i eth0 -vvv -s0 -n 'udp port 67 or udp port 68'
```

Look for output similar to:

```text
Vendor-Class Option 60, length 32: "HTTPClient:Arch:00016:UNDI:003001"
```

or:

```text
Vendor-Class Option 60, length 31: "PXEClient:Arch:00009:UNDI:003001"
```

## Method 2: Use `tshark`

If `tshark` is available, it can print option 60 directly:

```bash
sudo tshark -i <iface> -Y 'bootp.option.type == 60' \
  -T fields \
  -e frame.time \
  -e ip.src \
  -e ip.dst \
  -e bootp.option.value.string
```

Example:

```bash
sudo tshark -i eth0 -Y 'bootp.option.type == 60' \
  -T fields \
  -e frame.time \
  -e ip.src \
  -e ip.dst \
  -e bootp.option.value.string
```

Typical result:

```text
Apr 16, 2026 10:15:42.100000000 CST    0.0.0.0    255.255.255.255    PXEClient:Arch:00009:UNDI:003001
```

## Method 3: Read From A Packet Capture File

Write the DHCP exchange to a pcap:

```bash
sudo tcpdump -i <iface> -s0 -n -w dhcp-option60.pcap 'udp port 67 or udp port 68'
```

Then inspect it later:

```bash
tshark -r dhcp-option60.pcap -Y 'bootp.option.type == 60' \
  -T fields \
  -e bootp.option.value.string
```

## Quick Shell Decoder

If you already have the raw option 60 string, this shell snippet classifies it:

```bash
decode_option60() {
  local value="$1"
  case "$value" in
    HTTPClient:*)
      echo "native firmware HTTP boot support advertised"
      ;;
    PXEClient:*)
      echo "classic PXE firmware advertised; no native firmware HTTP implied"
      ;;
    *)
      echo "unexpected or unsupported option 60 value"
      ;;
  esac
}
```

Example:

```bash
decode_option60 'HTTPClient:Arch:00016:UNDI:003001'
decode_option60 'PXEClient:Arch:00009:UNDI:003001'
```

## Decode The Architecture Portion

Option 60 often embeds an architecture code:

- `Arch:00016` -> `EFI_X86_64_HTTP`
- `Arch:00010` -> `EFI_ARM64_HTTP`
- `Arch:00009` -> `EFI_X86_64`
- `Arch:00000` -> `INTEL_X86PC`

You can extract that field with shell tools:

```bash
echo 'HTTPClient:Arch:00016:UNDI:003001' | awk -F: '{print $3}'
```

or map it with a small script:

```bash
decode_option60_arch() {
  local value="$1"
  local arch
  arch="$(printf '%s\n' "$value" | awk -F: '{print $3}')"
  case "$arch" in
    00016) echo "EFI_X86_64_HTTP" ;;
    00010) echo "EFI_ARM64_HTTP" ;;
    00009) echo "EFI_X86_64" ;;
    00000) echo "INTEL_X86PC" ;;
    *) echo "unknown architecture code: $arch" ;;
  esac
}
```

## Practical Interpretation

- If option 60 starts with `HTTPClient`, the firmware is advertising native HTTP boot support.
- If option 60 starts with `PXEClient`, the firmware is advertising PXE boot semantics.
- If option 60 is missing or unexpected, Smee should treat the client as unsupported or not reliably classifiable from option 60 alone.

## Recommended Capture Flow

For a real machine under test:

1. Start `tcpdump` or `tshark` on the provisioning interface.
2. Power on the machine or reboot the NIC into network boot.
3. Capture the first DHCP DISCOVER or REQUEST packet.
4. Read option 60.
5. Use the prefix:
   - `HTTPClient` for native HTTP firmware
   - `PXEClient` for PXE-only firmware

This is the simplest way to validate what the NIC firmware is actually advertising to Smee.
