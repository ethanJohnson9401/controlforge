package parser

import (
	"fmt"

	"github.com/ethanJohnson9401/controlforge/internal/ast"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

type Parser struct {
	lexer        *lexer.Lexer
	currentToken lexer.Token
	peekToken    lexer.Token
	errors       []string
}

func (p *Parser) nextToken() {
	p.currentToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		lexer:  l,
		errors: []string{},
	}

	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) currentTokenIs(t lexer.TokenType) bool {
	return p.currentToken.Type == t
}

func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) currentError(expected string) {
	// Construct the diagnostic.
	errorMsg := fmt.Sprintf(
		"%d:%d: expected %s, got %s instead",
		p.currentToken.Line,
		p.currentToken.Column,
		expected,
		p.currentToken.Type.String(),
	)
	// Append it to p.errors.
	p.errors = append(p.errors, errorMsg)
}

func (p *Parser) peekError(t lexer.TokenType) {
	errorMsg := fmt.Sprintf(
		"%d:%d: expected next token to be %s, got %s instead",
		p.peekToken.Line,
		p.peekToken.Column,
		t.String(),
		p.peekToken.Type.String(),
	)
	p.errors = append(p.errors, errorMsg)
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{
		Token: p.currentToken,
		Value: p.currentTokenIs(lexer.TokenTrue),
	}
}

func (p *Parser) parseNumericLiteral() ast.Expression {
	kind := ast.NumericInteger

	if p.currentTokenIs(lexer.TokenRealLiteral) {
		kind = ast.NumericReal
	}

	return &ast.NumericLiteral{
		Token: p.currentToken,

		Text: p.currentToken.Literal,

		Kind: kind,
	}
}

func (p *Parser) parseUnaryExpression() ast.Expression {
	expression := &ast.UnaryExpression{
		Token:    p.currentToken,
		Operator: p.currentToken.Type.String(),
	}

	p.nextToken()

	expression.Right = p.parseExpression(precedencePrefix)

	if expression.Right == nil {
		return nil
	}

	return expression
}

func (p *Parser) parseBinaryExpression(left ast.Expression) ast.Expression {
	expression := &ast.BinaryExpression{
		Token:    p.currentToken,
		Left:     left,
		Operator: p.currentToken.Type.String(),
	}

	// Save the current operator's precedence.
	currPrecedence := p.currentPrecedence()

	// Advance to the right operand.
	p.nextToken()

	// Recursively parse the right operand using saved precedence.
	expression.Right = p.parseExpression(currPrecedence)

	// Return nil if the right operand is invalid.
	if expression.Right == nil {
		return nil
	}

	return expression
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	// Advance past the opening parenthesis.
	p.nextToken()

	// Parse the inner expression.
	ex := p.parseExpression(precedenceLowest)

	// Propagate invalid expression errors.
	if ex == nil {
		return nil
	}

	// Validate and consume the closing parenthesis.
	if !p.expectPeek(lexer.TokenRightParen) {
		return nil
	}

	return ex
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	var left ast.Expression

	switch p.currentToken.Type {
	case lexer.TokenIdentifier:
		left = p.parseIdentifier()

	case lexer.TokenTrue, lexer.TokenFalse:
		left = p.parseBooleanLiteral()

	case lexer.TokenIntegerLiteral,
		lexer.TokenRealLiteral:

		left = p.parseNumericLiteral()

	case lexer.TokenNot,
		lexer.TokenPlus,
		lexer.TokenMinus:

		left = p.parseUnaryExpression()

	case lexer.TokenLeftParen:
		left = p.parseGroupedExpression()

	default:
		p.currentError("expression")
		return nil
	}

	if left == nil {
		return nil
	}

	for p.peekPrecedence() > precedence {
		// Advance to the binary operator.
		p.nextToken()
		// Parse the binary expression and update left.
		left = p.parseBinaryExpression(left)
		// Return nil if parsing failed.
		if left == nil {
			return nil
		}
	}

	return left
}

func (p *Parser) parseAssignmentStatement() ast.Statement {
	statement := &ast.AssignmentStatement{
		Target: &ast.Identifier{
			Token: p.currentToken,
			Value: p.currentToken.Literal,
		},
	}

	if !p.expectPeek(lexer.TokenAssign) {
		return nil
	}

	statement.Token = p.currentToken

	p.nextToken()

	statement.Value = p.parseExpression(precedenceLowest)

	if statement.Value == nil {
		return nil
	}

	if !p.expectPeek(lexer.TokenSemicolon) {
		return nil
	}

	return statement
}

func (p *Parser) parseVariableDeclaration(
	kind ast.VariableKind,
) *ast.VariableDeclaration {
	declaration := &ast.VariableDeclaration{
		Token: p.currentToken,

		Name: &ast.Identifier{
			Token: p.currentToken,
			Value: p.currentToken.Literal,
		},

		Kind: kind,
	}

	if !p.expectPeek(lexer.TokenColon) {
		return nil
	}

	// Advance to the declared primitive type.
	p.nextToken()

	if !p.currentToken.Type.IsDataType() {
		p.currentError("data type")

		return nil
	}

	// Store the canonical type spelling.
	declaration.DataType =
		p.currentToken.Type.String()

	if !p.expectPeek(lexer.TokenSemicolon) {
		return nil
	}

	return declaration
}

func (p *Parser) parseVariableBlock() []*ast.VariableDeclaration {
	var kind ast.VariableKind

	// Determine the variable kind.
	switch p.currentToken.Type {
	case lexer.TokenVar:
		kind = ast.VariableInternal

	case lexer.TokenVarInput:
		kind = ast.VariableInput

	case lexer.TokenVarOutput:
		kind = ast.VariableOutput

	default:
		return nil
	}

	declarations := make([]*ast.VariableDeclaration, 0)

	// Advance past the block keyword.
	p.nextToken()

	// Loop until END_VAR or EOF.
	for !(p.currentTokenIs(lexer.TokenEndVar) || p.currentTokenIs(lexer.TokenEOF)) {
		// Validate that the current token is an identifier.
		if !p.currentTokenIs(lexer.TokenIdentifier) {
			p.currentError("identifier")
			return nil
		}

		// Parse the variable declaration.
		decl := p.parseVariableDeclaration(kind)
		// Return nil if parsing failed.
		if decl == nil {
			return nil
		}
		// Append the declaration to the slice.
		declarations = append(declarations, decl)

		// Advance past the semicolon.
		p.nextToken()
	}

	if !p.currentTokenIs(lexer.TokenEndVar) {
		p.currentError("END_VAR")
		return nil
	}

	return declarations
}

func (p *Parser) ParseProgram() *ast.Program {
	// Validate that the current token is PROGRAM.
	if !p.currentTokenIs(lexer.TokenProgram) {
		p.currentError("PROGRAM")
		return nil
	}

	program := &ast.Program{
		// Preserve the PROGRAM token.
		Token: p.currentToken,
		// Initialize the declarations slice.
		Declarations: []*ast.VariableDeclaration{},
		// Initialize the statements slice.
		Statements: []ast.Statement{},
	}

	// Validate and consume the program name.
	if !p.expectPeek(lexer.TokenIdentifier) {
		return nil
	}

	// Construct the program's name identifier.
	program.Name = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	// Advance past the program name.
	p.nextToken()

	// Parse declaration blocks.
	for p.currentTokenIs(lexer.TokenVar) ||
		p.currentTokenIs(lexer.TokenVarInput) ||
		p.currentTokenIs(lexer.TokenVarOutput) {

		// Parse the variable block.
		decls := p.parseVariableBlock()

		// Return nil if parsing failed.
		if decls == nil {
			return nil
		}

		// Append all declarations to program.Declarations.
		program.Declarations = append(program.Declarations, decls...)

		// Advance past END_VAR.
		p.nextToken()
	}

	// Parse assignment statements.
	for p.currentTokenIs(lexer.TokenIdentifier) {
		// Parse the assignment statement.
		assignments := p.parseAssignmentStatement()
		// Return nil if parsing failed.
		if assignments == nil {
			return nil
		}
		// Append the statement to program.Statements.
		program.Statements = append(program.Statements, assignments)
		// Advance past the semicolon.
		p.nextToken()
	}

	// Validate END_PROGRAM.
	if !p.currentTokenIs(lexer.TokenEndProgram) {
		p.currentError("END_PROGRAM")
		return nil
	}
	// Validate and consume EOF.
	if !p.expectPeek(lexer.TokenEOF) {
		return nil
	}

	return program
}
