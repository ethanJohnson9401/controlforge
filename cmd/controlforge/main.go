package main

import (
	"fmt"
	"os"

	"github.com/ethanJohnson9401/controlforge/internal/codegen"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
	"github.com/ethanJohnson9401/controlforge/internal/parser"
	"github.com/ethanJohnson9401/controlforge/internal/semantic"
)

const (
	name        = "ControlForge"
	version     = "0.1.0-dev"
	description = "Structured Text to Arduino Compiler"
)

func printBanner() {
	printVersion()
	fmt.Println(description)
}

func printVersion() {
	fmt.Printf("%s v%s\n", name, version)
}

func printHelp() {
	printVersion()
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  controlforge <command>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  help            Display available commands")
	fmt.Println("  version         Display the current version")
	fmt.Println("  check <file>    Validate Structured Text source")
	fmt.Println("  tokens <file>   Display lexical tokens")
	fmt.Println("  ast <file>      Parse and print the abstract syntax tree")
	fmt.Println("  compile <file>  Generate Arduino C++ source")
}

func readSourceFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func checkCommand(args []string) {
	// Validate argument count.
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: controlforge check <file>")
		os.Exit(2)
	}
	// Read source file.
	source, err := readSourceFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Initialize lexer.
	l := lexer.New(source)
	// Initialize parser.
	p := parser.New(l)
	// Parse program.
	program := p.ParseProgram()
	// Report parser errors and exit if necessary.
	if len(p.Errors()) != 0 {
		for _, err := range p.Errors() {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	if program == nil {
		fmt.Fprintln(os.Stderr, "Error: parser returned no program")
		os.Exit(1)
	}
	// Initialize semantic analyzer.
	a := semantic.New()
	// Analyze program.
	valid := a.Analyze(program)
	// Report semantic errors and exit if necessary.
	if !valid {
		for _, err := range a.Errors() {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
	// Print successful validation message.
	fmt.Println("Validation successful.")
}

func printTokens(source string) {
	// Initialize the lexer.
	l := lexer.New(source)

	for {
		// Repeatedly retrieve tokens.
		token := l.NextToken()
		// Print each token.
		fmt.Println(token)
		// Stop after printing EOF.
		if token.Type == lexer.TokenEOF {
			break
		}
	}
}

func tokensCommand(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: controlforge tokens <file>")
		os.Exit(2)
	}

	source, err := readSourceFile(args[0])

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	printTokens(source)
}

func astCommand(args []string) {
	// Validate the number of arguments.
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: controlforge ast <file>")
		os.Exit(2)
	}
	// Read the source file.
	source, err := readSourceFile(args[0])
	// Handle file-reading errors.
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Initialize the lexer.
	l := lexer.New(source)
	// Initialize the parser.
	p := parser.New(l)
	// Parse the program.
	program := p.ParseProgram()
	// Handle parser diagnostics.
	if len(p.Errors()) > 0 {
		for _, message := range p.Errors() {
			// Print message to stderr.
			fmt.Fprintln(os.Stderr, message)
		}

		os.Exit(1)
	}

	if program == nil {
		fmt.Fprintln(os.Stderr, "Error: parser returned no program")
		os.Exit(1)
	}
	// Print the AST.
	fmt.Print(program.String())
}

func compileCommand(args []string) {
	// Validate that exactly one source file was provided.
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: controlforge compile <file>")
		os.Exit(2)
	}

	// Load the Structured Text source file into memory.
	source, err := readSourceFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Lexical and syntactic analysis:
	// Convert source into tokens, then construct the AST.
	p := parser.New(lexer.New(source))
	program := p.ParseProgram()

	// Report syntax errors before continuing compilation.
	if len(p.Errors()) > 0 {
		for _, msg := range p.Errors() {
			fmt.Fprintln(os.Stderr, msg)
		}
		os.Exit(1)
	}

	// Ensure the parser produced a valid AST.
	if program == nil {
		fmt.Fprintln(os.Stderr, "Error: parser returned no program")
		os.Exit(1)
	}

	// Semantic analysis:
	// Validate declarations, variable references, data types,
	// and read-only input restrictions.
	a := semantic.New()
	if !a.Analyze(program) {
		for _, msg := range a.Errors() {
			fmt.Fprintln(os.Stderr, msg)
		}
		os.Exit(1)
	}

	// Code generation:
	// Translate the validated AST into Arduino C++ source.
	g := codegen.New()
	if !g.Generate(program) {
		for _, msg := range g.Errors() {
			fmt.Fprintln(os.Stderr, msg)
		}
		os.Exit(1)
	}

	// Write generated source to stdout so users can display,
	// redirect, or pipe the output into another tool.
	fmt.Print(g.String())
}

func main() {

	if len(os.Args) == 1 {
		printBanner() // no args
		return
	}

	switch os.Args[1] {
	case "help":
		printHelp()

	case "version":
		printVersion()

	case "check":
		checkCommand(os.Args[2:])

	case "tokens":
		tokensCommand(os.Args[2:])

	case "ast":
		astCommand(os.Args[2:])

	case "compile":
		compileCommand(os.Args[2:])

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n", os.Args[1])
		os.Exit(2)
	}

}
