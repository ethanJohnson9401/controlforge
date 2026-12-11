package circuit

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/components"
)

func schematicSymbolKind(
	definitionID string,
) (SchematicSymbolKind, string, error) {
	switch definitionID {
	case components.ComponentLED:
		return SymbolLED, "D", nil

	case components.ComponentResistor:
		return SymbolResistor, "R", nil

	case components.ComponentPushButton:
		return SymbolPushButton, "SW", nil

	case components.ComponentSPSTSwitch:
		return SymbolSwitch, "SW", nil

	default:
		return "", "", fmt.Errorf(
			"no external schematic symbol for %q",
			definitionID,
		)
	}
}

// schematicComponentValue returns a readable
// description of the configured component.
func schematicComponentValue(
	instance components.Instance,
) string {
	switch instance.DefinitionID {
	case components.ComponentResistor:
		resistance := instance.Parameters["resistance_ohm"]

		tolerance := instance.Parameters["tolerance_percent"]

		power := instance.Parameters["power_rating_mw"]

		return fmt.Sprintf(
			"%d Ω, ±%d%%, %d mW",
			resistance,
			tolerance,
			power,
		)

	case components.ComponentLED:
		voltage := instance.Parameters["forward_voltage_mv"]

		current := instance.Parameters["target_current_ma"]

		return fmt.Sprintf(
			"Vf min %.2f V, target %d mA",
			float64(voltage)/1000,
			current,
		)

	case components.ComponentPushButton:
		return "Normally open"

	case components.ComponentSPSTSwitch:
		return "SPST"

	default:
		return ""
	}
}

// makeSchematicTerminal creates a positioned
// terminal and its labeled wire stub.
func makeSchematicTerminal(
	netlist Netlist,
	endpoint NetEndpoint,
	label string,
	position ScenePoint,
	extendLeft bool,
) (SchematicTerminal, error) {
	net, exists := netlist.NetForEndpoint(endpoint)

	if !exists {
		return SchematicTerminal{}, fmt.Errorf(
			"missing net for %s.%s",
			endpoint.OwnerID,
			endpoint.TerminalID,
		)
	}

	end := position

	if extendLeft {
		end.X -= 80
	} else {
		end.X += 80
	}

	return SchematicTerminal{
		Endpoint: endpoint,

		Label: label,

		Position: position,

		LabelPosition: ScenePoint{
			X: end.X,
			Y: end.Y - 12,
		},

		NetID:   net.ID,
		NetName: net.Name,
		NetKind: net.Kind,

		Stub: []ScenePoint{
			position,
			end,
		},
	}, nil
}

func makeComponentSymbol(
	netlist Netlist,
	component NetlistComponent,
	reference string,
	bounds SceneBounds,
) (SchematicSymbol, error) {
	definition, err := component.Instance.Definition()

	if err != nil {
		return SchematicSymbol{}, err
	}

	kind, _, err := schematicSymbolKind(definition.ID)

	if err != nil {
		return SchematicSymbol{}, err
	}

	symbol := SchematicSymbol{
		ID: component.Instance.ID,

		Reference: reference,

		Kind: kind,

		Name: definition.Name,

		Value: schematicComponentValue(
			component.Instance,
		),

		Variable: component.Variable,

		DefinitionID: definition.ID,

		Generated: component.Generated,

		Bounds: bounds,

		Terminals: []SchematicTerminal{},
	}

	// All currently supported external
	// symbols have two logical terminals.
	if len(definition.Terminals) != 2 {
		return SchematicSymbol{}, fmt.Errorf(
			"unsupported schematic terminal count for %q",
			definition.ID,
		)
	}

	terminalIDs := []string{"p1", "p2"}

	if definition.ID == components.ComponentLED {
		// Preserve diode polarity:
		// anode on the left, cathode on the right.
		terminalIDs = []string{"anode", "cathode"}
	}

	for index, terminalID := range terminalIDs {
		logical, exists := definition.GetTerminal(
			terminalID,
		)

		if !exists {
			return SchematicSymbol{}, fmt.Errorf(
				"missing logical terminal %q",
				terminalID,
			)
		}

		position := ScenePoint{
			X: bounds.X,
			Y: bounds.Y + bounds.Height/2,
		}

		if index == 1 {
			position.X += bounds.Width
		}

		terminal, err := makeSchematicTerminal(
			netlist,
			componentEndpoint(
				component.Instance.ID,
				terminalID,
			),
			logical.Label,
			position,
			index == 0,
		)

		if err != nil {
			return SchematicSymbol{}, err
		}

		symbol.Terminals = append(
			symbol.Terminals,
			terminal,
		)
	}

	return symbol, nil
}
