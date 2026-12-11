package circuit

import (
	"fmt"
	"sort"

	"github.com/ethanJohnson9401/controlforge/internal/hardware"
)

const (
	schematicMargin = 80

	schematicBoardWidth = 280

	schematicPinSpacing = 44

	schematicComponentWidth = 140

	schematicComponentHeight = 80

	schematicComponentSpacing = 170
)

// GenerateSchematic generates a validated
// electrical netlist and schematic scene.
func GenerateSchematic(
	request DesignRequest,
) SchematicResult {
	electrical := GenerateNetlist(request)

	result := SchematicResult{
		Electrical: electrical,

		Errors: append(
			[]string{},
			electrical.Errors...,
		),

		Warnings: append(
			[]string{},
			electrical.Warnings...,
		),
	}

	if !electrical.Success ||
		electrical.Netlist == nil {
		return result
	}

	scene, err := BuildSchematic(
		*electrical.Netlist,
	)

	if err != nil {
		result.Errors = append(
			result.Errors,
			err.Error(),
		)

		return result
	}

	result.Scene = &scene
	result.Success = true

	result.Warnings = append(
		result.Warnings,
		scene.Warnings...,
	)

	return result
}

// BuildSchematic creates a deterministic named-net
// schematic from a validated electrical netlist.
func BuildSchematic(
	netlist Netlist,
) (SchematicScene, error) {
	if err := netlist.Validate(); err != nil {
		return SchematicScene{}, err
	}

	scene, err := buildSchematicScene(netlist)

	if err != nil {
		return SchematicScene{}, err
	}

	if err := scene.Validate(netlist); err != nil {
		return SchematicScene{}, err
	}

	return scene, nil
}

func buildSchematicScene(
	netlist Netlist,
) (SchematicScene, error) {
	board, err := hardware.GetBoardProfile(
		netlist.BoardID,
	)

	if err != nil {
		return SchematicScene{}, err
	}

	scene := SchematicScene{
		BoardID: board.ID,

		Symbols: []SchematicSymbol{},

		OnboardComponents: []SchematicOnboardComponent{},

		Nets: []ElectricalNet{},

		Warnings: []string{
			"Matching net identifiers represent electrically connected nodes.",
			"This schematic is a circuit proposal, not a complete electrical safety certification.",
		},
	}

	// Copy all logical net data so that
	// the schematic owns its endpoint slices.
	for _, net := range netlist.Nets {
		net.Endpoints = append(
			[]NetEndpoint{},
			net.Endpoints...,
		)

		sort.Slice(
			net.Endpoints,
			func(i, j int) bool {
				a := net.Endpoints[i]
				b := net.Endpoints[j]

				if a.Kind != b.Kind {
					return a.Kind < b.Kind
				}

				if a.OwnerID != b.OwnerID {
					return a.OwnerID < b.OwnerID
				}

				return a.TerminalID < b.TerminalID
			},
		)

		scene.Nets = append(scene.Nets, net)
	}

	sort.Slice(scene.Nets, func(i, j int) bool {
		return scene.Nets[i].ID <
			scene.Nets[j].ID
	})

	boardSymbol, err := makeBoardSymbol(
		netlist,
		board,
	)

	if err != nil {
		return SchematicScene{}, err
	}

	scene.Symbols = append(
		scene.Symbols,
		boardSymbol,
	)

	items := append(
		[]NetlistComponent{},
		netlist.Components...,
	)

	sort.Slice(items, func(i, j int) bool {
		return items[i].Instance.ID <
			items[j].Instance.ID
	})

	references := make(map[string]int)

	componentIndex := 0

	componentX := schematicMargin +
		schematicBoardWidth + 440

	maxY := boardSymbol.Bounds.Y +
		boardSymbol.Bounds.Height

	for _, component := range items {
		definition, err :=
			component.Instance.Definition()

		if err != nil {
			return SchematicScene{}, err
		}

		if component.Onboard {
			scene.OnboardComponents = append(
				scene.OnboardComponents,
				SchematicOnboardComponent{
					ID: component.Instance.ID,

					Name: definition.Name,

					Variable: component.Variable,

					PeripheralID: component.PeripheralID,

					BoardPinID: component.BoardPinID,
				},
			)

			continue
		}

		_, prefix, err := schematicSymbolKind(
			definition.ID,
		)

		if err != nil {
			return SchematicScene{}, err
		}

		references[prefix]++

		reference := fmt.Sprintf(
			"%s%d",
			prefix,
			references[prefix],
		)

		bounds := SceneBounds{
			X: componentX,

			Y: schematicMargin +
				componentIndex*schematicComponentSpacing,

			Width: schematicComponentWidth,

			Height: schematicComponentHeight,
		}

		symbol, err := makeComponentSymbol(
			netlist,
			component,
			reference,
			bounds,
		)

		if err != nil {
			return SchematicScene{}, err
		}

		scene.Symbols = append(
			scene.Symbols,
			symbol,
		)

		maxY = max(
			maxY,
			bounds.Y+bounds.Height,
		)

		componentIndex++
	}

	scene.Width = componentX +
		schematicComponentWidth + 280

	scene.Height = maxY + schematicMargin

	return scene, nil
}

func makeBoardSymbol(
	netlist Netlist,
	board *hardware.BoardProfile,
) (SchematicSymbol, error) {
	endpoints := make([]NetEndpoint, 0)

	for _, net := range netlist.Nets {
		for _, endpoint := range net.Endpoints {
			if endpoint.Kind == EndpointBoard {
				endpoints = append(
					endpoints,
					endpoint,
				)
			}
		}
	}

	sort.Slice(endpoints, func(i, j int) bool {
		return endpoints[i].TerminalID <
			endpoints[j].TerminalID
	})

	height := max(
		220,
		100+len(endpoints)*schematicPinSpacing,
	)

	symbol := SchematicSymbol{
		ID: "board",

		Reference: "U1",

		Kind: SymbolBoard,

		Name: board.Name,

		Value: board.Microcontroller,

		Bounds: SceneBounds{
			X: schematicMargin,

			Y: schematicMargin,

			Width: schematicBoardWidth,

			Height: height,
		},

		Terminals: []SchematicTerminal{},
	}

	for index, endpoint := range endpoints {
		position := ScenePoint{
			X: symbol.Bounds.X +
				symbol.Bounds.Width,

			Y: symbol.Bounds.Y + 60 +
				index*schematicPinSpacing,
		}

		terminal, err := makeSchematicTerminal(
			netlist,
			endpoint,
			endpoint.TerminalID,
			position,
			false,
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
