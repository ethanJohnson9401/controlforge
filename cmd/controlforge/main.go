package main

import (
	"fmt"
	"io"
	"os"

	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

const (
	name        = "ControlForge"
	version     = "0.1.0-dev"
	description = "Structured Text to Arduino Compiler"
)

// CLI stores the output streams used by command handlers,
// allowing commands to be tested without a real terminal.
type CLI struct {
	// Standard output writer.
	stdout io.Writer
	// Standard error writer.
	stderr io.Writer
}

// NewCLI constructs a CLI with configurable output streams.
func NewCLI(stdout, stderr io.Writer) *CLI {
	// Construct and return the CLI.
	return &CLI{
		stdout: stdout,
		stderr: stderr,
	}
}

func (c *CLI) printBanner() {
	c.printVersion()
	fmt.Fprintln(c.stdout, description)
}

func (c *CLI) printVersion() {
	fmt.Fprintf(c.stdout, "%s v%s\n", name, version)
}

func (c *CLI) printHelp() {
	c.printVersion()
	fmt.Fprintln(c.stdout)
	fmt.Fprintln(c.stdout, "Usage:")
	fmt.Fprintln(c.stdout, "  controlforge <command>")
	fmt.Fprintln(c.stdout)
	fmt.Fprintln(c.stdout, "Commands:")
	fmt.Fprintln(c.stdout, "  help            Display available commands")
	fmt.Fprintln(c.stdout, "  version         Display the current version")
	fmt.Fprintln(c.stdout, "  check <file>    Validate Structured Text source")
	fmt.Fprintln(c.stdout, "  tokens <file>   Display lexical tokens")
	fmt.Fprintln(c.stdout, "  ast <file>      Parse and print the abstract syntax tree")
	fmt.Fprintln(c.stdout, "  compile <file>  Generate Arduino C++ source")
}

func readSourceFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *CLI) checkCommand(args []string) int {
	// Load the source file.
	source, exitCode := c.loadCommandSource("check", args)
	if exitCode != 0 {
		return exitCode
	}

	// Validate the Structured Text source.
	result := compiler.Check(source)

	// Propagate compiler failures.
	if exitCode := c.reportErrors(result); exitCode != 0 {
		return exitCode
	}

	// Report successful validation.
	fmt.Fprintln(c.stdout, "Validation successful.")
	return 0
}

func (c *CLI) printTokens(source string) {
	// Initialize the lexer.
	l := lexer.New(source)

	for {
		// Repeatedly retrieve tokens.
		token := l.NextToken()
		// Print each token.
		fmt.Fprintln(c.stdout, token)
		// Stop after printing EOF.
		if token.Type == lexer.TokenEOF {
			break
		}
	}
}

func (c *CLI) tokensCommand(args []string) int {
	source, exitCode := c.loadCommandSource("tokens", args)
	if exitCode != 0 {
		return exitCode
	}

	c.printTokens(source)
	return 0
}

func (c *CLI) astCommand(args []string) int {
	// Load the source file.
	source, exitCode := c.loadCommandSource("ast", args)
	if exitCode != 0 {
		return exitCode
	}
	// Parse using compiler.Parse().
	result := compiler.Parse(source)
	// Report diagnostics.
	exitCode = c.reportErrors(result)
	if exitCode != 0 {
		return exitCode
	}
	// Print the AST.
	fmt.Fprint(c.stdout, result.Program.String())
	return 0
}

func (c *CLI) compileCommand(args []string) int {
	// Load the source file.
	source, exitCode := c.loadCommandSource("compile", args)
	if exitCode != 0 {
		return exitCode
	}
	// Compile using compiler.Compile().
	result := compiler.Compile(source)
	// Report diagnostics.
	exitCode = c.reportErrors(result)
	if exitCode != 0 {
		return exitCode
	}
	// Print the generated C++.
	fmt.Fprint(c.stdout, result.Output)
	return 0
}

// loadCommandSource validates arguments and loads the source file.
func (c *CLI) loadCommandSource(command string, args []string) (string, int) {
	if len(args) != 1 {
		fmt.Fprintf(c.stderr, "Usage: controlforge %s <file>\n", command)
		return "", 2
	}

	source, err := readSourceFile(args[0])
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		return "", 1
	}

	return source, 0
}

// reportErrors prints compiler diagnostics and returns
// the corresponding exit code.
func (c *CLI) reportErrors(result *compiler.Result) int {
	// Return if result.Success() is true.
	if result.Success() {
		return 0
	}
	// Iterate through result.Errors.
	for _, err := range result.Errors {
		fmt.Fprintln(c.stderr, err)
	}

	return 1
}

// Run dispatches CLI commands and returns the
// corresponding process exit code.
func (c *CLI) Run(args []string) int {
	// Print the banner if no arguments exist.
	if len(args) == 0 {
		c.printBanner()
		return 0
	}
	// Dispatch commands using a switch statement.
	switch args[0] {
	case "help":
		c.printHelp()
		return 0

	case "version":
		c.printVersion()
		return 0

	case "check":
		return c.checkCommand(args[1:])

	case "tokens":
		return c.tokensCommand(args[1:])

	case "ast":
		return c.astCommand(args[1:])

	case "compile":
		return c.compileCommand(args[1:])

	default:
		fmt.Fprintf(c.stderr, "Error: unknown command '%s'\n", args[0])
		return 2
	}
}

func main() {
	cli := NewCLI(os.Stdout, os.Stderr)
	os.Exit(cli.Run(os.Args[1:]))
}
