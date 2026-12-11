package firmware

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const discoveryFixture = `{
	"detected_ports": [
		{
			"matching_boards": [
				{
					"name": "Arduino UNO R4 WiFi",
					"fqbn": "arduino:renesas_uno:unor4wifi"
				}
			],
			"port": {
				"address": "/dev/ttyACM0",
				"label": "/dev/ttyACM0",
				"protocol": "serial",
				"protocol_label": "Serial Port (USB)",
				"properties": {
					"manufacturer": "Arduino",
					"pid": "0x1002",
					"vid": "0x2341",
					"serialNumber": "TEST123"
				},
				"hardware_id": "TEST123"
			}
		},
		{
			"port": {
				"address": "/dev/ttyS0",
				"label": "/dev/ttyS0",
				"protocol": "serial",
				"protocol_label": "Serial Port",
				"properties": {}
			}
		}
	]
}`

const unoR4FQBN = "arduino:renesas_uno:unor4wifi"

func TestParseBoardDiscovery(t *testing.T) {
	ports, err := ParseBoardDiscovery(
		[]byte(discoveryFixture),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(ports) != 2 {
		t.Fatalf(
			"expected 2 ports, got %d",
			len(ports),
		)
	}

	port := ports[0]

	if port.Address != "/dev/ttyACM0" {
		t.Error("incorrect port address")
	}

	if port.Protocol != "serial" {
		t.Error("incorrect protocol")
	}

	if port.HardwareID != "TEST123" {
		t.Error("incorrect hardware identifier")
	}

	if port.Properties["vid"] != "0x2341" {
		t.Error("incorrect vendor identifier")
	}

	if port.Properties["pid"] != "0x1002" {
		t.Error("incorrect product identifier")
	}

	if len(port.Boards) != 1 {
		t.Fatal("expected one matching board")
	}

	if port.Boards[0].FQBN != unoR4FQBN {
		t.Error("incorrect board FQBN")
	}
}

func TestParseBoardDiscoveryUnknownPort(t *testing.T) {
	ports, err := ParseBoardDiscovery(
		[]byte(discoveryFixture),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(ports) != 2 {
		t.Fatal("expected two ports")
	}

	port := ports[1]

	if port.Address != "/dev/ttyS0" {
		t.Error("incorrect unidentified port")
	}

	if len(port.Boards) != 0 {
		t.Error("unexpected matching boards")
	}

	if port.SupportsBoard(unoR4FQBN) {
		t.Error("unknown port reported compatibility")
	}
}

func TestParseBoardDiscoveryEmpty(t *testing.T) {
	for _, fixture := range []string{
		`{"detected_ports":[]}`,
		`{"detected_ports":null}`,
		`{}`,
	} {
		ports, err := ParseBoardDiscovery(
			[]byte(fixture),
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(ports) != 0 {
			t.Error("expected no connected ports")
		}
	}
}

func TestParseBoardDiscoveryInvalidJSON(t *testing.T) {
	_, err := ParseBoardDiscovery(
		[]byte(`{"detected_ports":`),
	)

	if err == nil {
		t.Fatal("expected JSON parsing failure")
	}
}

func TestParseBoardDiscoveryMissingAddress(t *testing.T) {
	_, err := ParseBoardDiscovery(
		[]byte(`{
			"detected_ports": [
				{"port": {"protocol": "serial"}}
			]
		}`),
	)

	if err == nil {
		t.Fatal("expected missing address error")
	}
}

func TestParseBoardDiscoveryMultipleMatches(t *testing.T) {
	fixture := `{
		"detected_ports": [
			{
				"matching_boards": [
					{
						"name": "Arduino Uno",
						"fqbn": "arduino:avr:uno"
					},
					{
						"name": "Arduino UNO R4 WiFi",
						"fqbn": "arduino:renesas_uno:unor4wifi"
					}
				],
				"port": {
					"address": "/dev/ttyACM0",
					"protocol": "serial"
				}
			}
		]
	}`

	ports, err := ParseBoardDiscovery(
		[]byte(fixture),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(ports) != 1 {
		t.Fatal("expected one port")
	}

	port := ports[0]

	if !port.SupportsBoard("arduino:avr:uno") {
		t.Error("missing Uno compatibility")
	}

	if !port.SupportsBoard(unoR4FQBN) {
		t.Error("missing Uno R4 compatibility")
	}
}

func TestDiscoverBoards(t *testing.T) {
	path := createMockCLI(
		t,
		`printf '%s\n' '`+discoveryFixture+`'`,
	)

	ports, err := DiscoverBoards(
		context.Background(),
		Toolchain{Path: path},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(ports) != 2 {
		t.Fatal("expected two discovered ports")
	}
}

func TestDiscoverBoardsArguments(t *testing.T) {
	path := createMockCLI(
		t,
		`if [ "$1" != "board" ]; then exit 1; fi
if [ "$2" != "list" ]; then exit 2; fi
if [ "$3" != "--json" ]; then exit 3; fi
if [ "$4" != "--no-color" ]; then exit 4; fi
printf '{"detected_ports":[]}\n'`,
	)

	_, err := DiscoverBoards(
		context.Background(),
		Toolchain{Path: path},
	)

	if err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverBoardsFailedExecution(t *testing.T) {
	path := createMockCLI(
		t,
		`printf 'discovery failed\n' >&2
exit 1`,
	)

	_, err := DiscoverBoards(
		context.Background(),
		Toolchain{Path: path},
	)

	if err == nil {
		t.Fatal("expected discovery failure")
	}

	if !strings.Contains(
		err.Error(),
		"discovery failed",
	) {
		t.Error("missing discovery diagnostics")
	}
}

func TestDiscoverBoardsMissingToolchain(t *testing.T) {
	_, err := DiscoverBoards(
		context.Background(),
		Toolchain{},
	)

	if err == nil {
		t.Fatal("expected missing toolchain error")
	}
}

func TestDiscoverBoardsCancelled(t *testing.T) {
	path := createMockCLI(t, "exit 0")

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err := DiscoverBoards(
		ctx,
		Toolchain{Path: path},
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected cancellation, got %v",
			err,
		)
	}
}

func TestFindCompatiblePort(t *testing.T) {
	ports, err := ParseBoardDiscovery(
		[]byte(discoveryFixture),
	)
	if err != nil {
		t.Fatal(err)
	}

	port, err := FindCompatiblePort(
		ports,
		"/dev/ttyACM0",
		unoR4FQBN,
	)
	if err != nil {
		t.Fatal(err)
	}

	if port.Address != "/dev/ttyACM0" {
		t.Error("incorrect selected port")
	}
}

func TestFindCompatiblePortInvalidSelection(t *testing.T) {
	ports, err := ParseBoardDiscovery(
		[]byte(discoveryFixture),
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		address string
		fqbn    string
	}{
		{
			name:    "empty address",
			address: "",
			fqbn:    unoR4FQBN,
		},
		{
			name:    "empty board",
			address: "/dev/ttyACM0",
			fqbn:    "",
		},
		{
			name:    "missing port",
			address: "/dev/ttyACM9",
			fqbn:    unoR4FQBN,
		},
		{
			name:    "unknown board",
			address: "/dev/ttyS0",
			fqbn:    unoR4FQBN,
		},
		{
			name:    "incompatible board",
			address: "/dev/ttyACM0",
			fqbn:    "arduino:avr:uno",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := FindCompatiblePort(
				ports,
				test.address,
				test.fqbn,
			)

			if err == nil {
				t.Fatal("expected invalid port error")
			}
		})
	}
}

func TestFindCompatiblePortNonSerial(t *testing.T) {
	ports := []ConnectedPort{
		{
			Address:  "192.168.1.50",
			Protocol: "network",
			Boards: []BoardMatch{
				{FQBN: unoR4FQBN},
			},
		},
	}

	_, err := FindCompatiblePort(
		ports,
		"192.168.1.50",
		unoR4FQBN,
	)

	if err == nil {
		t.Fatal("expected nonserial port rejection")
	}
}
