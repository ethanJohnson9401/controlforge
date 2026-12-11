package circuit

// SchematicSymbolKind identifies the electrical
// symbol a renderer should draw.
type SchematicSymbolKind string

const (
	SymbolBoard      SchematicSymbolKind = "board"
	SymbolLED        SchematicSymbolKind = "led"
	SymbolResistor   SchematicSymbolKind = "resistor"
	SymbolPushButton SchematicSymbolKind = "push_button"
	SymbolSwitch     SchematicSymbolKind = "switch"
)

// SchematicTerminal describes a logical electrical
// terminal positioned within a schematic.
type SchematicTerminal struct {
	Endpoint NetEndpoint `json:"endpoint"`

	Label string `json:"label"`

	Position ScenePoint `json:"position"`

	LabelPosition ScenePoint `json:"labelPosition"`

	NetID string `json:"netId"`

	NetName string `json:"netName"`

	NetKind NetKind `json:"netKind"`

	// Stub connects the symbol terminal
	// to its named electrical net.
	Stub []ScenePoint `json:"stub"`
}

// SchematicSymbol describes one electrical
// symbol and its associated terminals.
type SchematicSymbol struct {
	ID string `json:"id"`

	Reference string `json:"reference"`

	Kind SchematicSymbolKind `json:"kind"`

	Name string `json:"name"`

	Value string `json:"value"`

	Variable string `json:"variable,omitempty"`

	DefinitionID string `json:"definitionId,omitempty"`

	Generated bool `json:"generated"`

	Bounds SceneBounds `json:"bounds"`

	Terminals []SchematicTerminal `json:"terminals"`
}

// SchematicOnboardComponent describes a component
// already connected internally on the board.
type SchematicOnboardComponent struct {
	ID string `json:"id"`

	Name string `json:"name"`

	Variable string `json:"variable"`

	PeripheralID string `json:"peripheralId"`

	BoardPinID string `json:"boardPinId"`
}

// SchematicScene contains electrical symbols
// and named connections.
//
// Matching net IDs represent the same electrical
// node, even without a continuous drawn wire.
type SchematicScene struct {
	BoardID string `json:"boardId"`

	Width int `json:"width"`

	Height int `json:"height"`

	Symbols []SchematicSymbol `json:"symbols"`

	OnboardComponents []SchematicOnboardComponent `json:"onboardComponents"`

	Nets []ElectricalNet `json:"nets"`

	Warnings []string `json:"warnings"`
}

// SchematicResult includes the electrical netlist
// from which the schematic was generated.
type SchematicResult struct {
	Success bool `json:"success"`

	Electrical NetlistResult `json:"electrical"`

	Scene *SchematicScene `json:"scene,omitempty"`

	Errors []string `json:"errors"`

	Warnings []string `json:"warnings"`
}

// GetSymbol returns an independent copy of
// the requested symbol.
func (s SchematicScene) GetSymbol(
	id string,
) (SchematicSymbol, bool) {
	for _, symbol := range s.Symbols {
		if symbol.ID != id {
			continue
		}

		result := symbol

		result.Terminals = append(
			[]SchematicTerminal{},
			symbol.Terminals...,
		)

		for i := range result.Terminals {
			result.Terminals[i].Stub = append(
				[]ScenePoint{},
				symbol.Terminals[i].Stub...,
			)
		}

		return result, true
	}

	return SchematicSymbol{}, false
}

// TerminalsForNet returns all schematic terminals
// belonging to one logical electrical net.
func (s SchematicScene) TerminalsForNet(
	netID string,
) []SchematicTerminal {
	result := make([]SchematicTerminal, 0)

	for _, symbol := range s.Symbols {
		for _, terminal := range symbol.Terminals {
			if terminal.NetID != netID {
				continue
			}

			terminal.Stub = append(
				[]ScenePoint{},
				terminal.Stub...,
			)

			result = append(result, terminal)
		}
	}

	return result
}
