package constant

import "fmt"

const (
	// MacAddrFormatColon is a MAC address format with colon delimiters between pairs of characters.
	MacAddrFormatColon MACFormat = "colon"
	// MacAddrFormatDot is a MAC address format with dot delimiters between groups of 4 characters.
	MacAddrFormatDot MACFormat = "dot"
	// MacAddrFormatDash is a MAC address format with dash delimiters between pairs of characters.
	MacAddrFormatDash MACFormat = "dash"
	// MacAddrFormatNoDelimiter removes all delimiters from a MAC address. Note that this is not a valid MAC address format.
	// It is useful for cases where delimiters can potentially cause issues, such as in URLs.
	MacAddrFormatNoDelimiter MACFormat = "no-delimiter"
	// MacAddrFormatEmpty converts a MAC address to an empty string. Note that this is not a valid MAC address format.
	MacAddrFormatEmpty MACFormat = "empty"

	// IPXEBinaryIPXEEFI is the Tinkerbell built and embedded iPXE binary for UEFI x86_64 architectures.
	IPXEBinaryIPXEEFI IPXEBinary = "ipxe.efi"
	// IPXEBinarySNPARM64 is the Tinkerbell built and embedded iPXE binary for UEFI ARM64 architectures using iPXE's Simple Network Protocol (SNP).
	IPXEBinarySNPARM64 IPXEBinary = "snp-arm64.efi"
	// IPXEBinarySNPAMD64 is the Tinkerbell built and embedded iPXE binary for UEFI x86_64 architectures using iPXE's Simple Network Protocol (SNP).
	IPXEBinarySNPAMD64 IPXEBinary = "snp-x86_64.efi"
	// IPXEBinaryUndionlyKPXE is the Tinkerbell built and embedded iPXE binary for BIOS x86 architectures.
	IPXEBinaryUndionlyKPXE IPXEBinary = "undionly.kpxe"
	// IPXEBinaryISOEFIAMD64 is the Tinkerbell built and embedded iPXE binary for UEFI x86_64 architectures in ISO format.
	IPXEBinaryISOEFIAMD64 IPXEBinary = "ipxe.iso"
	// IPXEBinaryIMGEFIAMD64 is the Tinkerbell built and embedded iPXE binary for UEFI x86_64 architectures in IMG format.
	IPXEBinaryIMGEFIAMD64 IPXEBinary = "ipxe-efi.img"

	// AttributesAnnotation is the annotation key used to store agent attributes on any object.
	AttributesAnnotation = "tinkerbell.org/agent-attributes"
)

// MACFormat is a format for a MAC address.
type MACFormat string

func (m MACFormat) String() string {
	return string(m)
}

// IPXEBinary is a type for iPXE binary names.
type IPXEBinary string

func (i IPXEBinary) String() string {
	return string(i)
}

const (
	// BootProfileLegacy preserves Smee's current netboot behavior.
	BootProfileLegacy BootProfile = "legacy"
	// BootProfilePXEChainloadHTTP forces a PXE/TFTP first stage and HTTP iPXE script second stage.
	BootProfilePXEChainloadHTTP BootProfile = "pxe-chainload-http"
)

// BootProfile describes how Smee should build netboot responses for PXE-capable machines.
type BootProfile string

func (b BootProfile) String() string {
	return string(b)
}

func (b *BootProfile) Set(s string) error {
	switch BootProfile(s) {
	case "", BootProfileLegacy, BootProfilePXEChainloadHTTP:
		if s == "" {
			*b = BootProfileLegacy
			return nil
		}
		*b = BootProfile(s)
		return nil
	default:
		return fmt.Errorf("invalid boot profile: %q, must be one of [%s, %s]", s, BootProfileLegacy, BootProfilePXEChainloadHTTP)
	}
}

func (b *BootProfile) Type() string {
	return "boot-profile"
}
