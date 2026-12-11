package circuit

import (
	"fmt"
	"sort"

	"github.com/ethanJohnson9401/controlforge/internal/components"
)

type netlistBuilder struct {
	netlist Netlist

	netIndices map[string]int

	componentIDs map[string]bool

	endpointNets map[NetEndpoint]string
}

func newNetlistBuilder(
	boardID string,
) *netlistBuilder {
	return &netlistBuilder{
		netlist: Netlist{
			BoardID:    boardID,
			Components: []NetlistComponent{},
			Nets:       []ElectricalNet{},
		},

		netIndices:   make(map[string]int),
		componentIDs: make(map[string]bool),
		endpointNets: make(map[NetEndpoint]string),
	}
}

func (b *netlistBuilder) addComponent(
	component NetlistComponent,
) error {
	id := component.Instance.ID

	if b.componentIDs[id] {
		return fmt.Errorf(
			"duplicate component instance %q",
			id,
		)
	}

	if err := component.Instance.Validate(); err != nil {
		return err
	}

	component.Instance = copyInstance(
		component.Instance,
	)

	b.componentIDs[id] = true

	b.netlist.Components = append(
		b.netlist.Components,
		component,
	)

	return nil
}

func (b *netlistBuilder) connect(
	id string,
	name string,
	kind NetKind,
	endpoints ...NetEndpoint,
) error {
	// Check all endpoint assignments before
	// changing the builder's state.

	for _, endpoint := range endpoints {
		if previous, exists :=
			b.endpointNets[endpoint]; exists {

			if previous != id {
				return fmt.Errorf(
					"terminal %s.%s belongs to both %s and %s",
					endpoint.OwnerID,
					endpoint.TerminalID,
					previous,
					id,
				)
			}
		}
	}

	index, exists := b.netIndices[id]

	if exists {
		net := b.netlist.Nets[index]

		if net.Kind != kind ||
			net.Name != name {
			return fmt.Errorf(
				"conflicting definition for net %q",
				id,
			)
		}
	} else {
		index = len(b.netlist.Nets)

		b.netIndices[id] = index

		b.netlist.Nets = append(
			b.netlist.Nets,
			ElectricalNet{
				ID:        id,
				Name:      name,
				Kind:      kind,
				Endpoints: []NetEndpoint{},
			},
		)
	}

	net := &b.netlist.Nets[index]

	for _, endpoint := range endpoints {
		// Connecting a terminal to its existing
		// net is idempotent.
		//
		// Shared ground and power endpoints
		// therefore appear only once.

		if _, exists :=
			b.endpointNets[endpoint]; exists {
			continue
		}

		b.endpointNets[endpoint] = id

		net.Endpoints = append(
			net.Endpoints,
			endpoint,
		)
	}

	return nil
}

func (b *netlistBuilder) connectGround(
	endpoints ...NetEndpoint,
) error {
	return b.connect(
		"gnd",
		"GND",
		NetGround,

		append(
			[]NetEndpoint{
				boardEndpoint("GND"),
			},
			endpoints...,
		)...,
	)
}

func (b *netlistBuilder) connectSupply(
	endpoints ...NetEndpoint,
) error {
	return b.connect(
		"power-5v",
		"5V",
		NetPower,

		append(
			[]NetEndpoint{
				boardEndpoint("5V"),
			},
			endpoints...,
		)...,
	)
}

func (b *netlistBuilder) addPrimary(
	design CircuitDesign,
) error {
	if design.Component == nil {
		return fmt.Errorf(
			"missing primary component for %q",
			design.Variable,
		)
	}

	definition, err := design.Component.Definition()

	if err != nil {
		return err
	}

	component := NetlistComponent{
		Instance:  *design.Component,
		Variable:  design.Variable,
		Generated: false,
		Onboard:   !definition.External,
	}

	if component.Onboard {
		component.PeripheralID =
			definition.RequiredPeripheral

		component.BoardPinID =
			design.PinID
	}

	return b.addComponent(component)
}

func (b *netlistBuilder) addSupporting(
	design CircuitDesign,
) error {
	for _, instance := range design.SupportingComponents {
		if err := b.addComponent(
			NetlistComponent{
				Instance:  instance,
				Variable:  design.Variable,
				Generated: true,
				Onboard:   false,
			},
		); err != nil {
			return err
		}
	}

	return nil
}

// supportingResistor verifies that the supported
// circuit topology has exactly one resistor.
func supportingResistor(
	design CircuitDesign,
) (components.Instance, error) {
	if len(design.SupportingComponents) != 1 {
		return components.Instance{}, fmt.Errorf(
			"%s requires exactly one supporting resistor",
			design.Variable,
		)
	}

	instance := design.SupportingComponents[0]

	if instance.DefinitionID != components.ComponentResistor {
		return components.Instance{}, fmt.Errorf(
			"%s requires a resistor",
			design.Variable,
		)
	}

	return instance, nil
}

// finish establishes deterministic ordering
// for serialization and rendering.
func (b *netlistBuilder) finish() Netlist {
	sort.Slice(
		b.netlist.Components,
		func(i, j int) bool {
			return b.netlist.Components[i].Instance.ID <
				b.netlist.Components[j].Instance.ID
		},
	)

	sort.Slice(
		b.netlist.Nets,
		func(i, j int) bool {
			return b.netlist.Nets[i].ID <
				b.netlist.Nets[j].ID
		},
	)

	for index := range b.netlist.Nets {
		endpoints := b.netlist.Nets[index].Endpoints

		sort.Slice(
			endpoints,
			func(i, j int) bool {
				a := endpoints[i]
				c := endpoints[j]

				if a.Kind != c.Kind {
					return a.Kind < c.Kind
				}

				if a.OwnerID != c.OwnerID {
					return a.OwnerID < c.OwnerID
				}

				return a.TerminalID < c.TerminalID
			},
		)
	}

	return b.netlist
}
