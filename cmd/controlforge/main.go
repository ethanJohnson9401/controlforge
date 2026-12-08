package main

import (
	"fmt"
	"os"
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
	fmt.Println("  check <file>    Display source contents and byte count")
}

func readSourceFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func checkCommand(args []string) {
	if len(args) != 1 {
		if len(args) > 1 {
			fmt.Fprintln(os.Stderr, "Error: too many arguments")
		} else {
			fmt.Fprintln(os.Stderr, "Error: missing source file path")
		}
		fmt.Fprintln(os.Stderr, "Usage: controlforge check <file>")
		os.Exit(2)
	} // args checks

	data, err := readSourceFile(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: unable to read '%s': %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Printf("Reading: %s\n\n", args[0])
	fmt.Println(data)
	fmt.Printf("\nSource size: %d bytes\n", len(data))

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

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n", os.Args[1])
		os.Exit(2)
	}

}
