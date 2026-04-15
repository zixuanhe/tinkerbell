//go:build linux

package reservation

import (
	"context"
	"net"
	"net/netip"
	"net/url"
	"testing"

	"github.com/go-logr/logr"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/iana"
	"github.com/tinkerbell/tinkerbell/pkg/constant"
	"github.com/tinkerbell/tinkerbell/smee/internal/dhcp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/nettest"
)

type mockPXENIC struct {
	mac        net.HardwareAddr
	clientType string
	arch       iana.Arch
	userClass  string
}

func newMockPXENIC(mac net.HardwareAddr, clientType string, arch iana.Arch) mockPXENIC {
	return mockPXENIC{mac: mac, clientType: clientType, arch: arch}
}

func (n mockPXENIC) withUserClass(userClass string) mockPXENIC {
	n.userClass = userClass
	return n
}

func (n mockPXENIC) discover() *dhcpv4.DHCPv4 {
	return n.packet(dhcpv4.MessageTypeDiscover)
}

func (n mockPXENIC) request() *dhcpv4.DHCPv4 {
	return n.packet(dhcpv4.MessageTypeRequest)
}

func (n mockPXENIC) packet(msgType dhcpv4.MessageType) *dhcpv4.DHCPv4 {
	opts := []dhcpv4.Option{
		dhcpv4.OptMessageType(msgType),
		dhcpv4.OptClassIdentifier(n.clientType),
		dhcpv4.OptClientArch(n.arch),
		dhcpv4.OptGeneric(dhcpv4.OptionClientNetworkInterfaceIdentifier, []byte{0x01, 0x02, 0x03, 0x04}),
		dhcpv4.OptGeneric(dhcpv4.OptionClientMachineIdentifier, []byte{0x00, 0x10, 0x32, 0x54, 0x76, 0x98, 0xba, 0xdc, 0xfe, 0x10, 0x32, 0x54, 0x76, 0x98, 0xba, 0xdc, 0xfe}),
	}
	if n.userClass != "" {
		opts = append(opts, dhcpv4.OptUserClass(n.userClass))
	}

	return &dhcpv4.DHCPv4{
		OpCode:       dhcpv4.OpcodeBootRequest,
		ClientHWAddr: n.mac,
		Options:      dhcpv4.OptionsFromList(opts...),
	}
}

func exchangeWithReservationHandler(t *testing.T, h Handler, req *dhcpv4.DHCPv4) *dhcpv4.DHCPv4 {
	t.Helper()

	conn, err := nettest.NewLocalPacketListener("udp")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	pc, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()

	peer := &net.UDPAddr{IP: net.IP{127, 0, 0, 1}, Port: pc.LocalAddr().(*net.UDPAddr).Port}
	con := ipv4.NewPacketConn(conn)
	if err := con.SetControlMessage(ipv4.FlagInterface, true); err != nil {
		t.Fatal(err)
	}

	lo, err := net.InterfaceByName("lo")
	if err != nil {
		t.Fatal(err)
	}

	h.Handle(context.Background(), con, dhcp.Packet{
		Peer: peer,
		Pkt:  req,
		Md:   &dhcp.Metadata{IfName: lo.Name, IfIndex: lo.Index},
	})

	reply, err := client(pc)
	if err != nil {
		t.Fatal(err)
	}

	return reply
}

func TestMockPXENICBootProfiles(t *testing.T) {
	mac := net.HardwareAddr{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}
	ip := netip.MustParseAddr("127.0.0.1")
	httpBinServer, _ := url.Parse("http://127.0.0.1:8080/ipxe/binary")
	ipxeScript := func(*dhcpv4.DHCPv4) *url.URL {
		u, _ := url.Parse("http://127.0.0.1:8080/auto.ipxe")
		return u
	}

	handler := Handler{
		Log:     logr.Discard(),
		Backend: &mockBackend{allowNetboot: true},
		IPAddr:  ip,
		Netboot: Netboot{
			Enabled:           true,
			IPXEBinServerTFTP: netip.MustParseAddrPort("127.0.0.1:69"),
			IPXEBinServerHTTP: httpBinServer,
			IPXEScriptURL:     ipxeScript,
		},
	}

	t.Run("native firmware HTTP client keeps direct HTTP boot under chainload profile", func(t *testing.T) {
		chainloadHandler := handler
		chainloadHandler.Netboot.BootProfile = constant.BootProfilePXEChainloadHTTP
		nic := newMockPXENIC(mac, "HTTPClient:Arch:00016:UNDI:003001", iana.EFI_X86_64_HTTP)
		reply := exchangeWithReservationHandler(t, chainloadHandler, nic.discover())

		if got, want := reply.MessageType(), dhcpv4.MessageTypeOffer; got != want {
			t.Fatalf("message type = %v, want %v", got, want)
		}
		if got, want := reply.BootFileName, "http://127.0.0.1:8080/ipxe/binary/01:02:03:04:05:06/ipxe.efi"; got != want {
			t.Fatalf("bootfile = %q, want %q", got, want)
		}
		if got, want := reply.ServerIPAddr.String(), "127.0.0.1"; got != want {
			t.Fatalf("next server = %q, want %q", got, want)
		}
	})

	t.Run("pxe-only firmware chainloads iPXE before HTTP", func(t *testing.T) {
		chainloadHandler := handler
		chainloadHandler.Netboot.BootProfile = constant.BootProfilePXEChainloadHTTP

		firmwareNIC := newMockPXENIC(mac, "PXEClient:Arch:00009:UNDI:003001", iana.EFI_X86_64)
		firstStage := exchangeWithReservationHandler(t, chainloadHandler, firmwareNIC.discover())

		if got, want := firstStage.BootFileName, "ipxe.efi"; got != want {
			t.Fatalf("first-stage bootfile = %q, want %q", got, want)
		}
		if got, want := firstStage.ServerIPAddr.String(), "127.0.0.1"; got != want {
			t.Fatalf("first-stage next server = %q, want %q", got, want)
		}

		secondStageNIC := firmwareNIC.withUserClass(dhcp.Tinkerbell.String())
		secondStage := exchangeWithReservationHandler(t, chainloadHandler, secondStageNIC.request())

		if got, want := secondStage.MessageType(), dhcpv4.MessageTypeAck; got != want {
			t.Fatalf("second-stage message type = %v, want %v", got, want)
		}
		if got, want := secondStage.BootFileName, "http://127.0.0.1:8080/auto.ipxe"; got != want {
			t.Fatalf("second-stage bootfile = %q, want %q", got, want)
		}
		if got, want := secondStage.ServerIPAddr.String(), "127.0.0.1"; got != want {
			t.Fatalf("second-stage next server = %q, want %q", got, want)
		}
	})
}
