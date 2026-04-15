# PXE NIC Boot Workflows

This document shows the boot-time workflow for two machine classes:

1. NIC firmware that supports native HTTP boot
2. NIC firmware that supports PXE but does not support native HTTP boot

The key difference is where HTTP becomes available:

- with native firmware HTTP support, the firmware can fetch the boot artifact directly over HTTP
- without native firmware HTTP support, the firmware must first boot iPXE over PXE/TFTP, and only then can later artifacts be fetched over HTTP

## Native Firmware HTTP Boot

```mermaid
sequenceDiagram
    box "NIC Hardware"
    participant Machine as "Machine Firmware"
    end
    box "Smee"
    participant DHCP as "Smee DHCP"
    participant SmeeHTTP as "Smee HTTP"
    end
    participant Tink as "Tinkerbell Services"

    Machine->>DHCP: DHCP DISCOVER / REQUEST (HTTP-capable firmware)
    DHCP-->>Machine: IP configuration + HTTP boot artifact location
    Machine->>SmeeHTTP: Fetch HTTP boot artifact
    SmeeHTTP-->>Machine: Boot program or script
    Machine->>SmeeHTTP: Fetch next-stage boot assets over HTTP
    SmeeHTTP-->>Machine: iPXE script, kernel, initrd, or boot assets
    Machine->>Tink: Continue provisioning workflow
```

## PXE Firmware Without Native HTTP Support

```mermaid
sequenceDiagram
    box "NIC Hardware"
    participant Machine as "Machine Firmware"
    participant iPXE as "Tinkerbell iPXE"
    end
    box "Smee"
    participant DHCP as "Smee DHCP"
    participant SmeeTFTP as "Smee TFTP"
    participant SmeeHTTP as "Smee HTTP"
    end
    participant Tink as "Tinkerbell Services"

    Machine->>DHCP: Initial DHCP DISCOVER / REQUEST (PXE firmware)
    DHCP-->>Machine: IP configuration + first-stage iPXE binary via TFTP
    Machine->>SmeeTFTP: Download iPXE binary
    SmeeTFTP-->>Machine: Architecture-specific iPXE binary
    Machine->>iPXE: Execute downloaded iPXE binary

    iPXE->>DHCP: Second DHCP DISCOVER / REQUEST (iPXE stage)
    DHCP-->>iPXE: IP configuration + HTTP URL for auto.ipxe
    iPXE->>SmeeHTTP: Fetch auto.ipxe over HTTP
    SmeeHTTP-->>iPXE: auto.ipxe script
    iPXE->>SmeeHTTP: Fetch kernel and initrd over HTTP
    SmeeHTTP-->>iPXE: HookOS kernel and initrd
    iPXE->>Tink: Continue provisioning workflow
```

## Firmware Capability Detection

```mermaid
sequenceDiagram
    box "NIC Hardware"
    participant Machine as "Machine Firmware"
    participant iPXE as "Tinkerbell iPXE"
    end
    box "Smee"
    participant DHCP as "Smee DHCP"
    participant SmeeTFTP as "Smee TFTP"
    participant SmeeHTTP as "Smee HTTP"
    end
    participant Tink as "Tinkerbell Services"

    Machine->>DHCP: DHCP DISCOVER / REQUEST
    Note over Machine,DHCP: DHCP option 60 carries firmware class identifier
    DHCP->>DHCP: Read option 60
    alt option 60 starts with "HTTPClient"
        rect rgb(225, 245, 254)
        DHCP->>DHCP: Detect native firmware HTTP support
        DHCP-->>Machine: Return direct HTTP boot artifact
        Machine->>SmeeHTTP: Fetch HTTP boot artifact
        SmeeHTTP-->>Machine: iPXE binary or script
        Machine->>Tink: Continue provisioning workflow
        end
    else option 60 starts with "PXEClient"
        rect rgb(232, 245, 233)
        DHCP->>DHCP: Detect PXE-only firmware
        DHCP-->>Machine: Return first-stage iPXE binary for chainload
        Machine->>SmeeTFTP: Download iPXE binary
        SmeeTFTP-->>Machine: iPXE binary
        Machine->>iPXE: Execute iPXE
        iPXE->>DHCP: Second DHCP DISCOVER / REQUEST
        DHCP-->>iPXE: Return HTTP script URL
        iPXE->>SmeeHTTP: Fetch HTTP script
        SmeeHTTP-->>iPXE: auto.ipxe
        iPXE->>Tink: Continue provisioning workflow
        end
    else option 60 missing or unexpected
        rect rgb(255, 235, 238)
        DHCP->>DHCP: Treat as unsupported or non-netboot client
        end
    end
```

## Summary

- Native firmware HTTP support uses HTTP from the first firmware boot stage.
- PXE-only firmware uses TFTP only for the first-stage iPXE handoff.
- After iPXE is running, both paths can continue over HTTP.
