# ControlForge

An open-source Structured Text compiler and embedded control-system development toolkit written in Go.

## Overview

ControlForge aims to make microcontroller programming accessible to engineering students, hobbyists, and developers by translating a supported subset of IEC 61131-3 Structured Text into Arduino-compatible C++ firmware.

## Project Goals

- Simplify embedded control-system development.
- Support standardized industrial programming syntax.
- Generate readable and maintainable firmware.
- Automatically assign and validate hardware pins.
- Generate wiring diagrams and documentation.
- Provide an integrated control-system simulation environment.
- Support affordable, widely available microcontrollers.

## Planned Features

- [ ] Structured Text lexer
- [ ] Structured Text parser
- [ ] Abstract syntax tree
- [ ] Semantic analysis
- [ ] Arduino C++ code generation
- [ ] Hardware abstraction
- [ ] Automatic pin allocation
- [ ] Wiring documentation
- [ ] Arduino CLI integration
- [ ] Timers and counters
- [ ] Control-system simulation
- [ ] Cross-platform graphical interface

## Planned Hardware Support

- Arduino Uno R3
- Arduino Uno R4 WiFi

## Development

ControlForge is written in Go.

### Requirements

- Go 1.27.4 or later
- Git

### Build

```bash
go build -o bin/controlforge ./cmd/controlforge
```

### Run

```bash
go run ./cmd/controlforge
```

### Testing

```bash
go test ./...
```

## Project Status

ControlForge is currently in early development. Full IEC 61131-3 compliance is not currently supported.

Generated firmware is intended for educational and prototyping applications, not safety-critical industrial control systems.