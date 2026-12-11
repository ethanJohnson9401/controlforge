package components

import (
	"reflect"
	"testing"
)

func requireDefinition(
	t *testing.T,
	id string,
) Definition {
	t.Helper()

	definition, err := GetDefinition(id)

	if err != nil {
		t.Fatal(err)
	}

	return definition
}

func testLEDParameters() map[string]int {
	return map[string]int{
		"forward_voltage_mv": 2000,
		"target_current_ma":  5,
		"max_current_ma":     20,
	}
}

func TestCatalogValidation(t *testing.T) {
	if err := ValidateCatalog(); err != nil {
		t.Fatal(err)
	}

	if len(ListDefinitions()) != 5 {
		t.Fatal("expected five component definitions")
	}
}

func TestCatalogLookup(t *testing.T) {
	for _, id := range []string{
		ComponentLED,
		ComponentResistor,
		ComponentPushButton,
		ComponentSPSTSwitch,
		ComponentBuiltInLED,
	} {
		t.Run(id, func(t *testing.T) {
			definition := requireDefinition(t, id)

			if definition.ID != id {
				t.Error("incorrect component ID")
			}
		})
	}
}

func TestCatalogNormalizedLookup(t *testing.T) {
	definition := requireDefinition(t, " LED ")

	if definition.ID != ComponentLED {
		t.Error("normalization failed")
	}
}

func TestCatalogUnknownComponent(t *testing.T) {
	for _, id := range []string{
		"",
		"unknown",
		"servo",
	} {
		if _, err := GetDefinition(id); err == nil {
			t.Errorf(
				"accepted unsupported component %q",
				id,
			)
		}
	}
}

func TestLEDDefinition(t *testing.T) {
	led := requireDefinition(t, ComponentLED)

	if !led.Polarized || !led.External {
		t.Fatal("incorrect LED properties")
	}

	if led.Direction != DirectionOutput {
		t.Error("LED must be an output component")
	}

	anode, exists := led.GetTerminal("anode")

	if !exists || anode.Role != RoleAnode {
		t.Error("incorrect anode")
	}

	cathode, exists := led.GetTerminal("cathode")

	if !exists || cathode.Role != RoleCathode {
		t.Error("incorrect cathode")
	}

	for _, id := range []string{
		"forward_voltage_mv",
		"target_current_ma",
		"max_current_ma",
	} {
		parameter, exists := led.GetParameter(id)

		if !exists || !parameter.Required {
			t.Errorf(
				"missing required LED parameter %q",
				id,
			)
		}
	}
}

func TestResistorDefinition(t *testing.T) {
	resistor := requireDefinition(
		t,
		ComponentResistor,
	)

	if resistor.Polarized {
		t.Error("resistor must not be polarized")
	}

	if resistor.Direction != DirectionNone {
		t.Error("resistor must be a passive component")
	}

	if len(resistor.Terminals) != 2 {
		t.Fatal("expected two resistor terminals")
	}

	for _, terminal := range resistor.Terminals {
		if terminal.Role != RolePassive {
			t.Error("incorrect resistor terminal role")
		}
	}
}

func TestSwitchDefinitions(t *testing.T) {
	for _, id := range []string{
		ComponentPushButton,
		ComponentSPSTSwitch,
	} {
		definition := requireDefinition(t, id)

		if definition.Direction != DirectionInput {
			t.Error("switch must be an input component")
		}

		if definition.Polarized {
			t.Error("switch should not be polarized")
		}

		if len(definition.Terminals) != 2 {
			t.Fatal("expected two logical contacts")
		}

		for _, terminal := range definition.Terminals {
			if terminal.Role != RoleContact {
				t.Error("incorrect contact role")
			}
		}
	}
}

func TestBuiltInLEDDefinition(t *testing.T) {
	led := requireDefinition(
		t,
		ComponentBuiltInLED,
	)

	if led.External {
		t.Error("built-in LED requires no external wiring")
	}

	if len(led.Terminals) != 0 {
		t.Error("built-in LED exposes external terminals")
	}

	if led.RequiredPeripheral != "builtin-led" {
		t.Error("incorrect required board peripheral")
	}

	if led.Direction != DirectionOutput {
		t.Error("built-in LED must be an output")
	}
}

func TestCatalogDirectionFiltering(t *testing.T) {
	tests := []struct {
		direction MappingDirection
		count     int
	}{
		{DirectionInput, 2},
		{DirectionOutput, 2},
		{DirectionNone, 1},
		{"unknown", 0},
	}

	for _, test := range tests {
		definitions := DefinitionsForDirection(
			test.direction,
		)

		if len(definitions) != test.count {
			t.Errorf(
				"expected %d definitions for %s, got %d",
				test.count,
				test.direction,
				len(definitions),
			)
		}

		for _, definition := range definitions {
			if definition.Direction != test.direction {
				t.Error("incorrect filtered direction")
			}
		}
	}
}

func TestCatalogIsolation(t *testing.T) {
	first := requireDefinition(t, ComponentLED)
	second := requireDefinition(t, ComponentLED)

	first.Terminals[0].Label = "Modified"
	first.Parameters[0].Minimum = 999

	if second.Terminals[0].Label == "Modified" {
		t.Error("shared terminal data")
	}

	if second.Parameters[0].Minimum == 999 {
		t.Error("shared parameter data")
	}
}

func TestParameterResolution(t *testing.T) {
	definition := requireDefinition(t, ComponentLED)

	input := testLEDParameters()

	resolved, err := definition.ResolveParameters(
		input,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(input, resolved) {
		t.Error("incorrect resolved parameters")
	}

	resolved["target_current_ma"] = 10

	if input["target_current_ma"] != 5 {
		t.Error("parameter resolution mutated input")
	}
}

func TestParameterDefaults(t *testing.T) {
	definition := requireDefinition(
		t,
		ComponentPushButton,
	)

	definition.Parameters = append(
		definition.Parameters,
		ParameterDefinition{
			ID:       "example",
			Name:     "Example",
			Unit:     "mV",
			Minimum:  1,
			Maximum:  10,
			Default:  intValue(5),
			Required: true,
		},
	)

	resolved, err := definition.ResolveParameters(nil)

	if err != nil {
		t.Fatal(err)
	}

	if resolved["example"] != 5 {
		t.Error("default was not applied")
	}

	parameter, _ := definition.GetParameter("example")

	*parameter.Default = 9

	original, _ := definition.GetParameter("example")

	if *original.Default != 5 {
		t.Error("parameter lookup exposed default pointer")
	}
}

func TestInvalidParameters(t *testing.T) {
	tests := []struct {
		name   string
		modify func(map[string]int)
	}{
		{
			"unknown parameter",
			func(values map[string]int) {
				values["unknown"] = 5
			},
		},
		{
			"missing parameter",
			func(values map[string]int) {
				delete(values, "forward_voltage_mv")
			},
		},
		{
			"negative voltage",
			func(values map[string]int) {
				values["forward_voltage_mv"] = -1
			},
		},
		{
			"zero target current",
			func(values map[string]int) {
				values["target_current_ma"] = 0
			},
		},
		{
			"target exceeds maximum",
			func(values map[string]int) {
				values["target_current_ma"] = 21
			},
		},
		{
			"voltage above schema range",
			func(values map[string]int) {
				values["forward_voltage_mv"] = 10001
			},
		},
	}

	definition := requireDefinition(t, ComponentLED)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values := testLEDParameters()

			test.modify(values)

			if _, err := definition.ResolveParameters(
				values,
			); err == nil {
				t.Error("invalid parameters accepted")
			}
		})
	}
}

func TestComponentInstance(t *testing.T) {
	instance, err := NewInstance(
		"led-1",
		ComponentLED,
		"Status LED",
		testLEDParameters(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := instance.Validate(); err != nil {
		t.Fatal(err)
	}

	if instance.ID != "led-1" {
		t.Error("incorrect instance ID")
	}

	definition, err := instance.Definition()

	if err != nil {
		t.Fatal(err)
	}

	if definition.ID != ComponentLED {
		t.Error("incorrect instance definition")
	}

	current, exists := instance.Parameter(
		"target_current_ma",
	)

	if !exists || current != 5 {
		t.Error("incorrect instance current")
	}

	if _, exists := instance.Parameter("unknown"); exists {
		t.Error("unknown instance parameter found")
	}
}

func TestComponentInstanceWithoutParameters(t *testing.T) {
	for _, id := range []string{
		ComponentPushButton,
		ComponentSPSTSwitch,
		ComponentBuiltInLED,
	} {
		instance, err := NewInstance(
			"component-1",
			id,
			"Test component",
			nil,
		)

		if err != nil {
			t.Fatal(err)
		}

		if instance.Parameters == nil {
			t.Error("expected initialized parameter map")
		}
	}
}

func TestInvalidComponentInstances(t *testing.T) {
	tests := []struct {
		id           string
		definitionID string
		label        string
		parameters   map[string]int
	}{
		{
			"",
			ComponentPushButton,
			"Button",
			nil,
		},
		{
			"123",
			ComponentPushButton,
			"Button",
			nil,
		},
		{
			"button-1",
			ComponentPushButton,
			"",
			nil,
		},
		{
			"button-1",
			"unknown",
			"Button",
			nil,
		},
		{
			"led-1",
			ComponentLED,
			"LED",
			nil,
		},
	}

	for _, test := range tests {
		_, err := NewInstance(
			test.id,
			test.definitionID,
			test.label,
			test.parameters,
		)

		if err == nil {
			t.Error("invalid component instance accepted")
		}
	}
}

func TestInvalidDefinitions(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Definition)
	}{
		{
			"invalid ID",
			func(d *Definition) {
				d.ID = ""
			},
		},
		{
			"missing name",
			func(d *Definition) {
				d.Name = ""
			},
		},
		{
			"unknown kind",
			func(d *Definition) {
				d.Kind = "unknown"
			},
		},
		{
			"unknown direction",
			func(d *Definition) {
				d.Direction = "unknown"
			},
		},
		{
			"missing terminals",
			func(d *Definition) {
				d.Terminals = nil
			},
		},
		{
			"duplicate terminals",
			func(d *Definition) {
				d.Terminals = append(
					d.Terminals,
					d.Terminals[0],
				)
			},
		},
		{
			"unknown terminal role",
			func(d *Definition) {
				d.Terminals[0].Role = "unknown"
			},
		},
		{
			"duplicate parameters",
			func(d *Definition) {
				d.Parameters = append(
					d.Parameters,
					d.Parameters[0],
				)
			},
		},
		{
			"invalid parameter range",
			func(d *Definition) {
				d.Parameters[0].Minimum =
					d.Parameters[0].Maximum + 1
			},
		},
		{
			"invalid parameter default",
			func(d *Definition) {
				d.Parameters[0].Default = intValue(-1)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := requireDefinition(
				t,
				ComponentLED,
			)

			test.modify(&definition)

			if err := definition.Validate(); err == nil {
				t.Error("invalid definition accepted")
			}
		})
	}
}
