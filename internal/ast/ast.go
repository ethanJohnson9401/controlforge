package ast

import (
	"fmt"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

type Node interface {
	TokenLiteral() string
	String() string
	Line() int
	Column() int
}

type Expression interface {
	Node
	expressionNode()
}

type Statement interface {
	Node
	statementNode()
}

type Identifier struct {
	Token lexer.Token
	Value string
}

func (i *Identifier) expressionNode() {}

func (i *Identifier) TokenLiteral() string {
	return i.Token.Literal
}

func (i *Identifier) String() string {
	return i.Value
}

func (i *Identifier) Line() int {
	return i.Token.Line
}

func (i *Identifier) Column() int {
	return i.Token.Column
}

type BooleanLiteral struct {
	Token lexer.Token
	Value bool
}

func (b *BooleanLiteral) expressionNode() {}

func (b *BooleanLiteral) TokenLiteral() string {
	return b.Token.Literal
}

func (b *BooleanLiteral) String() string {
	if b.Value {
		return "TRUE"
	}
	return "FALSE"
}

func (b *BooleanLiteral) Line() int {
	return b.Token.Line
}

func (b *BooleanLiteral) Column() int {
	return b.Token.Column
}

type UnaryExpression struct {
	Token    lexer.Token
	Operator string
	Right    Expression
}

func (u *UnaryExpression) expressionNode() {}

func (u *UnaryExpression) TokenLiteral() string {
	return u.Token.Literal
}

func (u *UnaryExpression) String() string {
	return fmt.Sprintf("(%s %s)", u.Operator, u.Right.String())
}

func (u *UnaryExpression) Line() int {
	return u.Token.Line
}

func (u *UnaryExpression) Column() int {
	return u.Token.Column
}

type BinaryExpression struct {
	Token    lexer.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (b *BinaryExpression) expressionNode() {}

func (b *BinaryExpression) TokenLiteral() string {
	return b.Token.Literal
}

func (b *BinaryExpression) String() string {
	return fmt.Sprintf("(%s %s %s)", b.Left.String(), b.Operator, b.Right.String())
}

func (b *BinaryExpression) Line() int {
	return b.Token.Line
}

func (b *BinaryExpression) Column() int {
	return b.Token.Column
}

type AssignmentStatement struct {
	Token  lexer.Token
	Target *Identifier
	Value  Expression
}

func (a *AssignmentStatement) statementNode() {}

func (a *AssignmentStatement) TokenLiteral() string {
	return a.Token.Literal
}

func (a *AssignmentStatement) String() string {
	return fmt.Sprintf("%s := %s;", a.Target.String(), a.Value.String())
}

func (a *AssignmentStatement) Line() int {
	return a.Target.Line()
}

func (a *AssignmentStatement) Column() int {
	return a.Target.Column()
}

type VariableKind string

const (
	VariableInternal VariableKind = "VAR"
	VariableInput    VariableKind = "VAR_INPUT"
	VariableOutput   VariableKind = "VAR_OUTPUT"
)

type VariableDeclaration struct {
	Token    lexer.Token
	Name     *Identifier
	DataType string
	Kind     VariableKind
}

func (v *VariableDeclaration) TokenLiteral() string {
	return v.Token.Literal
}

func (v *VariableDeclaration) String() string {
	return fmt.Sprintf("%s: %s;", v.Name.String(), v.DataType)
}

func (v *VariableDeclaration) Line() int {
	return v.Name.Line()
}

func (v *VariableDeclaration) Column() int {
	return v.Name.Column()
}

type Program struct {
	Token        lexer.Token
	Name         *Identifier
	Declarations []*VariableDeclaration
	Statements   []Statement
}

func (p *Program) TokenLiteral() string {
	return p.Token.Literal
}

func (p *Program) String() string {
	var builder strings.Builder

	builder.WriteString("PROGRAM ")
	builder.WriteString(p.Name.String())
	builder.WriteString("\n\n")

	groups := make(map[VariableKind][]*VariableDeclaration)

	for _, decl := range p.Declarations {
		varKind := decl.Kind
		groups[varKind] = append(groups[varKind], decl)
	}

	kinds := []VariableKind{
		VariableInternal,
		VariableInput,
		VariableOutput,
	}

	for _, kind := range kinds {
		if len(groups[kind]) == 0 {
			continue
		}

		builder.WriteString(string(kind))
		builder.WriteString("\n")

		for _, decl := range groups[kind] {
			builder.WriteString("    ")
			builder.WriteString(decl.String())
			builder.WriteString("\n")
		}

		builder.WriteString("END_VAR")
		builder.WriteString("\n\n")
	}

	for _, stmt := range p.Statements {
		builder.WriteString(stmt.String())
		builder.WriteString("\n")
	}

	if len(p.Statements) > 0 {
		builder.WriteString("\n")
	}

	builder.WriteString("END_PROGRAM\n")

	return builder.String()
}

func (p *Program) Line() int {
	return p.Token.Line
}

func (p *Program) Column() int {
	return p.Token.Column
}
