package typesystem

import "strings"

// Category identifies the behavior of a primitive type.
type Category string

const (
	CategoryBoolean  Category = "boolean"
	CategorySigned   Category = "signed_integer"
	CategoryUnsigned Category = "unsigned_integer"
	CategoryReal     Category = "real"
)

// Canonical Structured Text primitive type names.
const (
	BOOL  = "BOOL"
	SINT  = "SINT"
	INT   = "INT"
	DINT  = "DINT"
	LINT  = "LINT"
	USINT = "USINT"
	UINT  = "UINT"
	UDINT = "UDINT"
	ULINT = "ULINT"
	REAL  = "REAL"
)

// Definition describes a supported primitive type.
type Definition struct {
	Name         string
	Category     Category
	Bits         int
	CPPType      string
	DefaultValue string
}

var definitions = [...]Definition{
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

var definitionsByName = func() map[string]Definition {
	result := make(map[string]Definition)

	for _, definition := range definitions {
		result[definition.Name] = definition
	}

	return result
}()

// Normalize returns the canonical spelling of a type.
func Normalize(name string) string {
	return strings.ToUpper(name)
}

// Lookup resolves a case-insensitive primitive type name.
func Lookup(name string) (Definition, bool) {
	definition, exists := definitionsByName[Normalize(name)]

	return definition, exists
}

// List returns an independent copy of the catalog.
func List() []Definition {
	return append([]Definition(nil), definitions[:]...)
}

// IsSupported reports whether the type exists.
func IsSupported(name string) bool {
	_, exists := Lookup(name)

	return exists
}

func (d Definition) IsBoolean() bool {
	return d.Category == CategoryBoolean
}

func (d Definition) IsSignedInteger() bool {
	return d.Category == CategorySigned
}

func (d Definition) IsUnsignedInteger() bool {
	return d.Category == CategoryUnsigned
}

func (d Definition) IsInteger() bool {
	return d.IsSignedInteger() ||
		d.IsUnsignedInteger()
}

func (d Definition) IsReal() bool {
	return d.Category == CategoryReal
}

func (d Definition) IsNumeric() bool {
	return d.IsInteger() || d.IsReal()
}

// CanAssign implements the initial strict assignment
// compatibility policy.
//
// Implicit numeric conversions will be introduced
// separately with explicit conversion semantics.
func CanAssign(target, source string) bool {
	targetType, targetExists := Lookup(target)
	sourceType, sourceExists := Lookup(source)

	return targetExists &&
		sourceExists &&
		targetType.Name == sourceType.Name
}
