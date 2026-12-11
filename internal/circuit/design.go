package circuit

import (
	"github.com/ethanJohnson9401/controlforge/internal/components"
	"github.com/ethanJohnson9401/controlforge/internal/electrical"
)

// Topology identifies the proposed electrical
// arrangement of a component circuit.
type Topology string

const (
	TopologyLEDSource Topology = "led_source"
	TopologyLEDSink   Topology = "led_sink"

	TopologyInternalPullup   Topology = "internal_pullup"
	TopologyExternalPullup   Topology = "external_pullup"
	TopologyExternalPulldown Topology = "external_pulldown"

	TopologyOnboard Topology = "onboard"
)

// DesignStatus describes the completeness of
// a circuit design proposal.
//
// Proposed does not mean electrically certified.
type DesignStatus string

const (
	DesignProposed DesignStatus = "proposed"
	DesignBlocked  DesignStatus = "blocked"
)

// DesignPolicy contains explicit engineering
// assumptions for the requested calculation.
//
// Zero-valued voltage and current constraints
// are treated as unavailable.
type DesignPolicy struct {
	MaximumDriveVoltageMV int `json:"maximumDriveVoltageMv"`

	MaximumSourceCurrentMA int `json:"maximumSourceCurrentMa"`

	MaximumSinkCurrentMA int `json:"maximumSinkCurrentMa"`

	MaximumPullCurrentMA int `json:"maximumPullCurrentMa"`

	MaximumPullResistanceOhm int `json:"maximumPullResistanceOhm"`

	ResistorTolerancePercent int `json:"resistorTolerancePercent"`

	ResistanceSeries electrical.ResistanceSeries `json:"resistanceSeries"`
}

// DesignRequest contains a complete source program,
// its hardware configuration, and calculation policy.
type DesignRequest struct {
	Source string `json:"source"`

	HardwareYAML string `json:"hardwareYaml"`

	Policy DesignPolicy `json:"policy"`
}

// CircuitDesign describes a proposed circuit
// for one Structured Text hardware variable.
type CircuitDesign struct {
	Variable string `json:"variable"`

	PinID string `json:"pinId"`

	Direction components.MappingDirection `json:"direction"`

	Status DesignStatus `json:"status"`

	Topology Topology `json:"topology,omitempty"`

	ActiveLow bool `json:"activeLow"`

	InputMode string `json:"inputMode,omitempty"`

	Component *components.Instance `json:"component,omitempty"`

	SupportingComponents []components.Instance `json:"supportingComponents"`

	LEDCalculation *electrical.LEDDesign `json:"ledCalculation,omitempty"`

	PullCalculation *electrical.PullDesign `json:"pullCalculation,omitempty"`

	Diagnostics []components.CompatibilityDiagnostic `json:"diagnostics"`
}

// DesignResult contains all circuit proposals.
//
// ReadyForNetlist means that the supported
// topologies can be represented as a netlist.
//
// It does not mean that the circuits have passed
// complete electrical safety validation.
type DesignResult struct {
	BoardID string `json:"boardId"`

	ReadyForNetlist bool `json:"readyForNetlist"`

	Policy DesignPolicy `json:"policy"`

	Circuits []CircuitDesign `json:"circuits"`

	Errors []string `json:"errors"`

	Warnings []string `json:"warnings"`
}

func (d *CircuitDesign) addDiagnostic(
	code string,
	severity components.DiagnosticSeverity,
	message string,
) {
	d.Diagnostics = append(
		d.Diagnostics,
		components.CompatibilityDiagnostic{
			Code:     code,
			Severity: severity,
			Message:  message,
		},
	)

	if severity == components.SeverityError {
		d.Status = DesignBlocked
	}
}

func (d *CircuitDesign) block(
	code string,
	message string,
) {
	d.addDiagnostic(
		code,
		components.SeverityError,
		message,
	)
}

func (d *CircuitDesign) warn(
	code string,
	message string,
) {
	d.addDiagnostic(
		code,
		components.SeverityWarning,
		message,
	)
}
