package hardware

// VoltageRange describes an operating voltage
// range in millivolts.
type VoltageRange struct {
	MinMV int `json:"minMv"`
	MaxMV int `json:"maxMv"`
}

// ElectricalProfile describes the electrical
// specifications of a target board.
type ElectricalProfile struct {
	LogicVoltageMV int          `json:"logicVoltageMv"`
	GPIOCurrentMA  int          `json:"gpioCurrentMa"`
	RecommendedVIN VoltageRange `json:"recommendedVin"`
}

// PinCapability describes a hardware function
// supported by a physical pin.
type PinCapability string

const (
	CapabilityDigitalInput  PinCapability = "digital_input"
	CapabilityDigitalOutput PinCapability = "digital_output"
	CapabilityAnalogInput   PinCapability = "analog_input"
	CapabilityAnalogOutput  PinCapability = "analog_output"
	CapabilityPWM           PinCapability = "pwm"

	CapabilityUART_RX PinCapability = "uart_rx"
	CapabilityUART_TX PinCapability = "uart_tx"

	CapabilitySPI_CS   PinCapability = "spi_cs"
	CapabilitySPI_MOSI PinCapability = "spi_mosi"
	CapabilitySPI_MISO PinCapability = "spi_miso"
	CapabilitySPI_SCK  PinCapability = "spi_sck"

	CapabilityI2C_SDA PinCapability = "i2c_sda"
	CapabilityI2C_SCL PinCapability = "i2c_scl"

	CapabilityCAN_RX PinCapability = "can_rx"
	CapabilityCAN_TX PinCapability = "can_tx"
)

// PinProfile describes an individual signal pin.
//
// ID is the stable identifier used by the circuit
// generator and future physical board renderer.
//
// Number corresponds to the Arduino pin number.
type PinProfile struct {
	ID             string          `json:"id"`
	Label          string          `json:"label"`
	Number         int             `json:"number"`
	Capabilities   []PinCapability `json:"capabilities"`
	LogicVoltageMV int             `json:"logicVoltageMv"`
	CurrentLimitMA int             `json:"currentLimitMa"`
	Reserved       bool            `json:"reserved"`
	ReservedReason string          `json:"reservedReason"`
}

// Supports reports whether a physical pin provides
// the requested hardware capability.
func (p PinProfile) Supports(
	capability PinCapability,
) bool {
	for _, candidate := range p.Capabilities {
		if candidate == capability {
			return true
		}
	}

	return false
}

// PowerRailKind identifies the electrical purpose
// of a board power connection.
type PowerRailKind string

const (
	PowerRailGround PowerRailKind = "ground"
	PowerRailOutput PowerRailKind = "output"
	PowerRailInput  PowerRailKind = "input"
)

// PowerRail describes a board power connection.
//
// VoltageMV is nominal. It does not guarantee the
// actual voltage under all supply conditions.
//
// A nil CurrentLimitMA indicates that a reliable
// current budget has not yet been established.
type PowerRail struct {
	ID             string        `json:"id"`
	Label          string        `json:"label"`
	Kind           PowerRailKind `json:"kind"`
	VoltageMV      int           `json:"voltageMv"`
	CurrentLimitMA *int          `json:"currentLimitMa"`
}

// BoardPeripheral describes a built-in feature
// that may be relevant to circuit generation.
type BoardPeripheral struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	PinID string `json:"pinId,omitempty"`
}

// CurrentWithinPinLimit performs a preliminary
// per-pin steady-state current check.
//
// Passing this check alone does not establish
// that the entire circuit is electrically safe.
func (p PinProfile) CurrentWithinPinLimit(
	currentMA int,
) bool {
	return currentMA >= 0 &&
		p.CurrentLimitMA > 0 &&
		currentMA <= p.CurrentLimitMA
}
