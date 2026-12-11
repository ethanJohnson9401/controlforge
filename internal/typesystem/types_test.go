package typesystem

import (
	"strings"
	"testing"
)

func TestPrimitiveCatalog(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		bits     int
		cpp      string
		initial  string
	}{
		{BOOL, CategoryBoolean, 1, "bool", "false"},
		{SINT, CategorySigned, 8, "int8_t", "0"},
		{INT, CategorySigned, 16, "int16_t", "0"},
		{DINT, CategorySigned, 32, "int32_t", "0"},
		{LINT, CategorySigned, 64, "int64_t", "0"},
		{USINT, CategoryUnsigned, 8, "uint8_t", "0"},
		{UINT, CategoryUnsigned, 16, "uint16_t", "0"},
		{UDINT, CategoryUnsigned, 32, "uint32_t", "0"},
		{ULINT, CategoryUnsigned, 64, "uint64_t", "0"},
		{REAL, CategoryReal, 32, "float", "0.0f"},
	}

	if len(List()) != len(tests) {
		t.Fatal("incorrect primitive type count")
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition, exists := Lookup(test.name)

			if !exists {
				t.Fatal("missing primitive type")
			}

			expected := Definition{
				Name:         test.name,
				Category:     test.category,
				Bits:         test.bits,
				CPPType:      test.cpp,
				DefaultValue: test.initial,
			}

			if definition != expected {
				t.Errorf(
					"expected %+v, got %+v",
					expected,
					definition,
				)
			}
		})
	}
}

func TestPrimitiveCaseInsensitivity(t *testing.T) {
	for _, definition := range List() {
		lower := strings.ToLower(definition.Name)

		actual, exists := Lookup(lower)

		if !exists || actual != definition {
			t.Errorf("failed lookup for %q", lower)
		}
	}
}

func TestPrimitiveUnknown(t *testing.T) {
	for _, name := range []string{
		"",
		"UNKNOWN",
		"STRING",
		"LREAL",
		"ARRAY",
		" INT ",
	} {
		if IsSupported(name) {
			t.Errorf("unexpected type %q", name)
		}
	}
}

func TestPrimitiveCategories(t *testing.T) {
	for _, definition := range List() {
		t.Run(definition.Name, func(t *testing.T) {
			if definition.IsBoolean() !=
				(definition.Name == BOOL) {
				t.Error("incorrect Boolean classification")
			}

			if definition.IsReal() !=
				(definition.Name == REAL) {
				t.Error("incorrect real classification")
			}

			if definition.IsNumeric() !=
				(definition.Name != BOOL) {
				t.Error("incorrect numeric classification")
			}

			expectedInteger :=
				definition.Name != BOOL &&
					definition.Name != REAL

			if definition.IsInteger() != expectedInteger {
				t.Error("incorrect integer classification")
			}

			if definition.IsSignedInteger() &&
				definition.IsUnsignedInteger() {
				t.Error("conflicting integer categories")
			}
		})
	}
}

func TestPrimitiveAssignmentCompatibility(t *testing.T) {
	for _, target := range List() {
		for _, source := range List() {
			expected := target.Name == source.Name

			if CanAssign(target.Name, source.Name) != expected {
				t.Errorf(
					"incorrect compatibility: %s := %s",
					target.Name,
					source.Name,
				)
			}
		}
	}

	if !CanAssign("int", "INT") {
		t.Error("assignment is not case insensitive")
	}

	if CanAssign("UNKNOWN", "UNKNOWN") {
		t.Error("unsupported types considered compatible")
	}
}

func TestPrimitiveCatalogIsolation(t *testing.T) {
	first := List()

	first[0].Name = "MODIFIED"

	second := List()

	if second[0].Name != BOOL {
		t.Error("catalog was modified externally")
	}

	definition, _ := Lookup(BOOL)

	definition.CPPType = "invalid"

	actual, _ := Lookup(BOOL)

	if actual.CPPType != "bool" {
		t.Error("lookup exposed mutable catalog state")
	}
}
