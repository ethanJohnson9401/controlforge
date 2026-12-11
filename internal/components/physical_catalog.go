package components

import "fmt"

func newLEDGeometry() Geometry {
	return Geometry{
		DefinitionID: ComponentLED,

		Width:  60,
		Height: 80,

		Illustrative: true,

		Terminals: []PhysicalTerminal{
			{
				ID:           "anode",
				ElectricalID: "anode",
				Label:        "A",

				Position: GeometryPoint{
					X: 18,
					Y: 80,
				},
			},
			{
				ID:           "cathode",
				ElectricalID: "cathode",
				Label:        "K",

				Position: GeometryPoint{
					X: 42,
					Y: 80,
				},
			},
		},
	}
}

func newResistorGeometry() Geometry {
	return Geometry{
		DefinitionID: ComponentResistor,

		Width:  120,
		Height: 30,

		Illustrative: true,

		Terminals: []PhysicalTerminal{
			{
				ID:           "lead-1",
				ElectricalID: "p1",
				Label:        "1",

				Position: GeometryPoint{
					X: 0,
					Y: 15,
				},
			},
			{
				ID:           "lead-2",
				ElectricalID: "p2",
				Label:        "2",

				Position: GeometryPoint{
					X: 120,
					Y: 15,
				},
			},
		},
	}
}

func newPushButtonGeometry() Geometry {
	return Geometry{
		DefinitionID: ComponentPushButton,

		Width:  80,
		Height: 70,

		Illustrative: true,

		// Illustrative two-contact package.
		//
		// Four-pin tactile packages require
		// their own verified terminal geometry.
		Terminals: []PhysicalTerminal{
			{
				ID:           "contact-1",
				ElectricalID: "p1",
				Label:        "1",

				Position: GeometryPoint{
					X: 0,
					Y: 35,
				},
			},
			{
				ID:           "contact-2",
				ElectricalID: "p2",
				Label:        "2",

				Position: GeometryPoint{
					X: 80,
					Y: 35,
				},
			},
		},
	}
}

func newSPSTSwitchGeometry() Geometry {
	return Geometry{
		DefinitionID: ComponentSPSTSwitch,

		Width:  90,
		Height: 70,

		Illustrative: true,

		Terminals: []PhysicalTerminal{
			{
				ID:           "contact-1",
				ElectricalID: "p1",
				Label:        "1",

				Position: GeometryPoint{
					X: 20,
					Y: 70,
				},
			},
			{
				ID:           "contact-2",
				ElectricalID: "p2",
				Label:        "2",

				Position: GeometryPoint{
					X: 70,
					Y: 70,
				},
			},
		},
	}
}

// GetGeometry retrieves independent illustrative
// geometry for an external component definition.
func GetGeometry(
	id string,
) (Geometry, error) {
	definition, err := GetDefinition(id)

	if err != nil {
		return Geometry{}, err
	}

	if !definition.External {
		return Geometry{}, fmt.Errorf(
			"component %q is onboard and has no external geometry",
			definition.ID,
		)
	}

	var geometry Geometry

	switch definition.ID {
	case ComponentLED:
		geometry = newLEDGeometry()

	case ComponentResistor:
		geometry = newResistorGeometry()

	case ComponentPushButton:
		geometry = newPushButtonGeometry()

	case ComponentSPSTSwitch:
		geometry = newSPSTSwitchGeometry()

	default:
		return Geometry{}, fmt.Errorf(
			"no physical geometry exists for %q",
			definition.ID,
		)
	}

	if err := geometry.Validate(
		definition,
	); err != nil {
		return Geometry{}, err
	}

	return geometry, nil
}

// ListGeometries returns physical geometry for
// all supported external component definitions.
func ListGeometries() ([]Geometry, error) {
	result := make([]Geometry, 0)

	for _, definition := range ListDefinitions() {
		if !definition.External {
			continue
		}

		geometry, err := GetGeometry(
			definition.ID,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, geometry)
	}

	return result, nil
}
