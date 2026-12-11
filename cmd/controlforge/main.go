package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ethanJohnson9401/controlforge/internal/compiler"
	"github.com/ethanJohnson9401/controlforge/internal/hardware"
	"github.com/ethanJohnson9401/controlforge/internal/lexer"
)

const (
	name        = "ControlForge"
	version     = "0.1.0-dev"
	description = "Structured Text to Arduino Compiler"
)

type CompileOptions struct {
	SourcePath   string
	HardwarePath string
	OutputPath   string
}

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
	fmt.Fprintln(c.stdout, "  controlforge <command> [options]")
	fmt.Fprintln(c.stdout)
	fmt.Fprintln(c.stdout, "Commands:")
	fmt.Fprintln(c.stdout, "  help       Display available commands")
	fmt.Fprintln(c.stdout, "  version    Display the current version")
	fmt.Fprintln(c.stdout, "  check      Validate Structured Text source")
	fmt.Fprintln(c.stdout, "  tokens     Display lexical tokens")
	fmt.Fprintln(c.stdout, "  ast        Parse and print the abstract syntax tree")
	fmt.Fprintln(c.stdout, "  compile    Generate Arduino C++ source")
	fmt.Fprintln(c.stdout, "  pinout     Generate a hardware pinout report")
	fmt.Fprintln(c.stdout)
	fmt.Fprintln(c.stdout, "Command Usage:")
	fmt.Fprintln(c.stdout, "  controlforge check <file> [--hardware <file>]")
	fmt.Fprintln(c.stdout, "  controlforge tokens <file>")
	fmt.Fprintln(c.stdout, "  controlforge ast <file>")
	fmt.Fprintln(c.stdout, "  controlforge compile <file> [--hardware <file>] [--output <file>]")
	fmt.Fprintln(c.stdout, "  controlforge pinout <file> --hardware <file>")
	fmt.Fprintln(c.stdout)
	fmt.Fprintln(c.stdout, "Options:")
	fmt.Fprintln(c.stdout, "  --hardware <file>   Hardware configuration YAML file")
	fmt.Fprintln(c.stdout, "  --output <file>     Generated Arduino sketch destination")
	fmt.Fprintln(c.stdout)
	fmt.Fprintln(c.stdout, "Examples:")
	fmt.Fprintln(c.stdout, "  controlforge check examples/sorter.st")
	fmt.Fprintln(c.stdout, "  controlforge compile examples/sorter.st")
	fmt.Fprintln(c.stdout, "  controlforge compile examples/sorter.st --hardware examples/hardware.yaml")
	fmt.Fprintln(c.stdout, "  controlforge compile examples/sorter.st --hardware examples/hardware.yaml --output sorter.ino")
	fmt.Fprintln(c.stdout, "  controlforge pinout examples/sorter.st --hardware examples/hardware.yaml")
}

func readSourceFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// writeOutputFile creates a generated Arduino sketch
// without overwriting an existing file.
func writeOutputFile(path string, output string) error {
	// Open the file using os.OpenFile().
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	// Return immediately if opening fails.
	if err != nil {
		return err
	}
	// Write the output using file.WriteString().
	_, writeErr := file.WriteString(output)
	// Close the file and capture any closing error.
	closeErr := file.Close()
	// If writing or closing failed, remove the incomplete file
	// and return the corresponding error.
	if writeErr != nil {
		// Remove the incomplete file.
		os.Remove(path)
		// Return writeErr.
		return writeErr
	}

	if closeErr != nil {
		// Remove the potentially incomplete file.
		os.Remove(path)
		// Return closeErr.
		return closeErr
	}
	// Return nil on success.
	return nil
}

func (c *CLI) checkCommand(args []string) int {
	// Parse command options.
	options, err := parseCompileOptions(args)
	// Report argument parsing errors and return 2.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		fmt.Fprintln(c.stderr, "Usage: controlforge check <file> [--hardware <file>]")
		return 2
	}
	// Reject the output option and return 2.
	if options.OutputPath != "" {
		fmt.Fprintln(c.stderr, "--output is not supported by check")
		return 2
	}
	// Read the Structured Text source file.
	source, err := readSourceFile(options.SourcePath)
	// Report file reading errors and return 1.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		return 1
	}
	// Declare a variable to hold the compiler result.
	var result *compiler.Result

	// If a hardware path is provided:
	//     Load the hardware configuration.
	//     Handle loading errors.
	//     Call compiler.CheckWithHardware().
	// Otherwise:
	//     Call compiler.Check().

	if options.HardwarePath != "" {
		// Load hardware configuration using hardware.LoadConfig().
		config, err := hardware.LoadConfig(options.HardwarePath)
		// Handle configuration loading errors.
		// Print the error and return 1.
		if err != nil {
			fmt.Fprintln(c.stderr, err)
			return 1
		}
		// Assign the result of compiler.CheckWithHardware().
		result = compiler.CheckWithHardware(source, config)
	} else {
		// Assign the result of compiler.Check().
		result = compiler.Check(source)
	}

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
	// Parse command options.
	options, err := parseCompileOptions(args)
	// Handle argument parsing errors and return 2.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		fmt.Fprintln(c.stderr, "Usage: controlforge compile <file> [--hardware <file>] [--output <file>]")
		return 2
	}
	// Read the Structured Text source file.
	source, err := readSourceFile(options.SourcePath)
	// Handle source loading errors and return 1.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		return 1
	}
	// Declare a variable to hold the compiler result.
	var result *compiler.Result

	// If a hardware configuration path is provided:
	//     Load the hardware configuration.
	//     Handle loading errors.
	//     Compile using compiler.CompileWithHardware().
	// Otherwise:
	//     Compile using compiler.Compile().
	if options.HardwarePath != "" {
		// Load the hardware configuration.
		config, err := hardware.LoadConfig(options.HardwarePath)
		// Handle configuration loading errors.
		if err != nil {
			fmt.Fprintln(c.stderr, err)
			return 1
		}
		// Assign the hardware-aware compilation result.
		result = compiler.CompileWithHardware(source, config)
	} else {
		// Assign the standard compilation result.
		result = compiler.Compile(source)
	}

	// Propagate compiler failures.
	if exitCode := c.reportErrors(result); exitCode != 0 {
		return exitCode
	}

	// Write the generated C++ to a file when requested.
	if options.OutputPath != "" {
		// Write the generated output without overwriting existing files.
		err := writeOutputFile(options.OutputPath, result.Output)
		// Handle file writing errors and return 1.
		if err != nil {
			fmt.Fprintln(c.stderr, err)
			return 1
		}
		// Print a success message containing the output path.
		fmt.Fprintf(c.stdout, "Generated Arduino sketch: %s\n", options.OutputPath)
		// Return 0.
		return 0
	}

	// Otherwise, print the generated C++.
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

// parseCompileOptions parses source and optional
// hardware and output paths.
func parseCompileOptions(args []string) (CompileOptions, error) {
	var options CompileOptions

	// Validate that a source argument exists.
	if len(args) == 0 {
		return options, fmt.Errorf("source file is required")
	}

	// Store and validate the source path.
	options.SourcePath = args[0]

	if options.SourcePath == "" ||
		strings.HasPrefix(options.SourcePath, "-") {
		return options, fmt.Errorf("invalid source file path")
	}

	// Create a flag set.
	flags := flag.NewFlagSet("compile", flag.ContinueOnError)
	// Disable automatic diagnostic output.
	flags.SetOutput(io.Discard)
	// Register the hardware flag.
	flags.StringVar(&options.HardwarePath, "hardware", "", "Hardware configuration file")
	// Register the output flag.
	flags.StringVar(&options.OutputPath, "output", "", "Output file path")
	// Parse args[1:] and handle errors.
	err := flags.Parse(args[1:])
	if err != nil {
		return options, err
	}
	// Reject remaining positional arguments.
	if flags.NArg() > 0 {
		return options, fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	// Validate explicitly supplied flag values.
	var validationErr error

	flags.Visit(func(f *flag.Flag) {
		// Preserve the first validation error.
		if validationErr != nil {
			return
		}

		// Reject empty or whitespace-only flag values.
		if strings.TrimSpace(f.Value.String()) == "" {
			validationErr = fmt.Errorf(
				"--%s requires a non-empty path",
				f.Name,
			)
		}
	})

	// Return the validation error if one exists.
	if validationErr != nil {
		return options, validationErr
	}
	// Return the populated options.
	return options, nil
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

// pinoutCommand generates a human-readable hardware
// pinout report for a Structured Text program.
func (c *CLI) pinoutCommand(args []string) int {
	// Parse command options.
	options, err := parseCompileOptions(args)
	// Report argument parsing errors and return 2.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		fmt.Fprintln(c.stderr,
			"Usage: controlforge pinout <file> --hardware <file>")
		return 2
	}
	// Reject a missing hardware configuration path.
	if options.HardwarePath == "" {
		fmt.Fprintln(c.stderr, "--hardware is required by pinout")
		return 2
	}
	// Reject the unsupported --output option.
	if options.OutputPath != "" {
		fmt.Fprintln(c.stderr, "--output is not supported by pinout")
		return 2
	}
	// Read the Structured Text source.
	source, err := readSourceFile(options.SourcePath)
	// Handle source reading errors.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		return 1
	}
	// Load the hardware configuration.
	config, err := hardware.LoadConfig(options.HardwarePath)
	// Handle hardware configuration loading errors.
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		return 1
	}
	// Generate the pinout report using compiler.GeneratePinout().
	report := compiler.GeneratePinout(source, config)
	// Propagate compiler diagnostics.
	if exitCode := c.reportErrors(report); exitCode != 0 {
		return exitCode
	}
	// Print the generated pinout report.
	fmt.Fprint(c.stdout, report.Pinout.String())
	// Return 0.
	return 0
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

	case "pinout":
		return c.pinoutCommand(args[1:])

	default:
		fmt.Fprintf(c.stderr, "Error: unknown command '%s'\n", args[0])
		return 2
	}
}

func main() {
	cli := NewCLI(os.Stdout, os.Stderr)
	os.Exit(cli.Run(os.Args[1:]))
}
