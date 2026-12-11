
# ControlForge

A source-available Structured Text compiler and embedded
control-system development toolkit written in Go.

## Overview

ControlForge makes microcontroller programming accessible to
engineering students, hobbyists, and developers by translating
a supported subset of IEC 61131-3 Structured Text into
Arduino-compatible C++.

## Project Goals

- Simplify embedded control-system development.
- Support standardized industrial programming syntax.
- Generate readable and maintainable firmware.
- Validate hardware pin assignments.
- Generate wiring diagrams and documentation.
- Provide an integrated control-system simulation environment.
- Support affordable, widely available microcontrollers.

## Current Features

- [x] Structured Text lexer
- [x] Structured Text parser
- [x] Abstract syntax tree
- [x] Semantic analysis
- [x] Boolean variables and expressions
- [x] Arduino C++ code generation
- [x] Hardware abstraction
- [x] YAML hardware configuration
- [x] Hardware mapping validation
- [x] PLC scan-cycle generation
- [x] Hardware pinout reports
- [x] Multi-board support
- [x] External Arduino CLI compilation verification
- [x] Automated native firmware compilation tests
- [ ] Automatic pin allocation
- [ ] Graphical wiring diagrams
- [ ] Integrated firmware compilation and upload commands
- [ ] Timers and counters
- [ ] Control-system simulation
- [ ] Cross-platform graphical interface

## Supported Hardware

| Board | Configuration ID | Architecture |
|---|---|---|
| Arduino Uno R3 | `arduino-uno` | AVR |
| Arduino Uno R4 WiFi | `arduino-uno-r4-wifi` | ARM |

Both boards support digital GPIO pins D2 through D13.

D0 and D1 are reserved for serial communication.

### Verification Status

- Arduino Uno R3: native firmware compilation verified.
- Arduino Uno R4 WiFi: native firmware compilation and
  physical onboard LED operation verified.

## Supported Structured Text

ControlForge currently supports:

- PROGRAM and END_PROGRAM
- VAR, VAR_INPUT, and VAR_OUTPUT
- BOOL
- TRUE and FALSE
- Variable assignments
- AND, OR, XOR, and NOT
- Grouped Boolean expressions

## Getting Started

### Requirements

- Go 1.27.4 or later
- Git
- Arduino CLI (optional, for native firmware compilation)

### Build

```bash
go build -o bin/controlforge ./cmd/controlforge
```

### Display Help

```bash
go run ./cmd/controlforge help
```

### Example Program

```iecst
PROGRAM Sorter

VAR_INPUT
    Button : BOOL;
    LimitSwitch : BOOL;
END_VAR

VAR_OUTPUT
    Motor : BOOL;
END_VAR

Motor := Button AND NOT LimitSwitch;

END_PROGRAM
```

### Hardware Configuration

```yaml
board: arduino-uno

inputs:
  Button:
    pin: 2
    mode: INPUT_PULLUP
    active_low: true

  LimitSwitch:
    pin: 3
    mode: INPUT_PULLUP
    active_low: true

outputs:
  Motor:
    pin: 9
    active_low: false
```

### Validate a Program

```bash
go run ./cmd/controlforge check examples/sorter.st \
    --hardware examples/hardware.yaml
```

### Generate a Pinout Report

```bash
go run ./cmd/controlforge pinout examples/sorter.st \
    --hardware examples/hardware.yaml
```

### Generate Arduino C++

```bash
mkdir -p build/sorter

go run ./cmd/controlforge compile examples/sorter.st \
    --hardware examples/hardware.yaml \
    --output build/sorter/sorter.ino
```

ControlForge does not overwrite existing output files.

### Compile Native Firmware

Install the Arduino AVR core:

```bash
arduino-cli core update-index
arduino-cli core install arduino:avr@1.8.8
```

Compile the generated sketch:

```bash
arduino-cli compile \
    --fqbn arduino:avr:uno \
    --output-dir build/firmware/sorter \
    build/sorter
```

### Arduino Uno R4 WiFi Example

Install the Renesas core:

```bash
arduino-cli core install arduino:renesas_uno@1.6.0
```

Generate the onboard LED example:

```bash
mkdir -p build/led_on

go run ./cmd/controlforge compile examples/led/led_on.st \
    --hardware examples/led/hardware.yaml \
    --output build/led_on/led_on.ino
```

Compile the firmware:

```bash
arduino-cli compile \
    --fqbn arduino:renesas_uno:unor4wifi \
    --output-dir build/firmware/led_on \
    build/led_on
```

Identify the connected board:

```bash
arduino-cli board list
```

Upload the firmware, replacing the port if necessary:

```bash
arduino-cli upload \
    --port /dev/ttyACM0 \
    --fqbn arduino:renesas_uno:unor4wifi \
    --input-dir build/firmware/led_on \
    build/led_on
```

## Compiler Architecture

```text
Structured Text Source
        |
        v
      Lexer
        |
        v
      Parser
        |
        v
Abstract Syntax Tree
        |
        v
 Semantic Analysis
        |
        v
 Hardware Validation
        |
        +----> Pinout Report
        |
        v
 Arduino C++ Generator
        |
        v
    Arduino CLI
        |
        v
 Microcontroller Firmware
```

Arduino CLI is currently an external tool and is not
required for Structured Text validation or C++ generation.

## Development

### Run Tests

```bash
go test ./...
```

### Race Detection

```bash
go test -race ./...
```

### Static Analysis

```bash
go vet ./...
```

### Coverage

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

### Native Firmware Integration Tests

The native firmware tests are disabled by default.

Install Arduino CLI and both supported board cores before
running them.

```bash
CONTROLFORGE_FIRMWARE_TESTS=1 \
    go test ./internal/compiler/... \
    -run '^TestFirmware' \
    -v -count=1 -timeout=15m
```

These tests compile firmware without uploading it to any
connected microcontroller.

## Continuous Integration

ControlForge uses GitHub Actions for:

- Go testing on Linux, Windows, and macOS.
- Static analysis and build verification.
- Native Arduino AVR and ARM firmware compilation.

The firmware integration environment uses:

- Arduino CLI 1.6.0
- Arduino AVR core 1.8.8
- Arduino Renesas Uno core 1.6.0

## Project Status

ControlForge is in early development.

Full IEC 61131-3 compliance is not currently supported.

External digital input behavior and real motor control have
not yet been physically verified.

Generated firmware is intended for educational and
prototyping applications, not safety-critical industrial
control systems.

Hardware pinout reports do not verify electrical circuit
safety or component compatibility.

## Licensing

ControlForge is source-available software licensed under the
PolyForm Noncommercial License 1.0.0, except where explicitly
stated otherwise.

- Noncommercial and educational use is permitted according
  to the license.
- Commercial use outside the license's permissions requires
  separate authorization.
- Users retain rights to their original programs.
- Embedded runtime code and firmware templates are intended
  to be separately licensed under MIT.
- No per-device royalties are imposed on firmware generated
  through authorized use.

See [LICENSE](LICENSE), [LICENSING.md](LICENSING.md),
and [NOTICE](NOTICE) for details.

Copyright (c) 2026 Ethan Johnson.
