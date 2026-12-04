# Modbus to API Gateway

A Go-based application that bridges Modbus communication protocols (RTU and TCP) with a RESTful API, allowing you to access Modbus device data through HTTP endpoints. Built with the Echo web framework for high performance and scalability.

## Table of Contents
- [Overview](#overview)
- [Architecture](#architecture)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)
- [API Endpoints](#api-endpoints)
- [Data Types](#data-types)
- [Examples](#examples)
- [Troubleshooting](#troubleshooting)

## Overview

This project provides a gateway that polls Modbus devices (using either RTU or TCP protocols) and exposes the collected data through a RESTful HTTP API powered by the Echo web framework. It's designed to integrate Modbus-enabled devices with modern applications and services that consume HTTP-based APIs.

## Architecture

The application consists of three main components:

1. **Modbus Poller** (`pkg/modbus/poller.go`): Continuously polls configured Modbus devices based on the configuration file.
2. **HTTP Server** (`pkg/http-server/server.go`): Exposes collected data via REST API endpoints using Echo framework.
3. **Config Loader** (`pkg/modbus/config.go`): Parses YAML configuration files to determine polling parameters and connection settings.

## Features

- Support for both Modbus RTU and TCP communication
- Configurable polling rates per task
- Multiple data type parsing (signed, unsigned, float, hex, binary)
- Concurrent polling tasks for multiple registers/functions
- Thread-safe data storage with read-write mutexes
- RESTful API endpoint to access collected data
- Support for different float byte orderings (ABCD, BADC, CDAB, DCBA)
- Built with Echo web framework for high performance
- Integrated logging and error recovery middleware
- Additional health check endpoint

## Prerequisites

- Go 1.23.1 or higher
- Access to Modbus devices (either RTU or TCP)
- For RTU: Serial port access on your system

## Installation

1. Clone the repository:
```bash
git clone https://github.com/your-repo/modbus_to_api.git
cd modbus_to_api
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o modbus_gateway ./cmd/app/main.go
```

The application uses the following key dependencies:
- `github.com/labstack/echo/v4`: High performance, minimalist Go web framework
- `github.com/labstack/echo/v4/middleware`: Echo middleware package
- `github.com/goburrow/modbus`: Modbus protocol implementation
- `gopkg.in/yaml.v3`: YAML parser

## Configuration

The application uses YAML configuration files located in the `config/` directory. Two example files are provided:
- `config_rtu.yaml`: For Modbus RTU communication
- `config_tcp.yaml`: For Modbus TCP communication

### Configuration Structure

```yaml
connection:
  mode: "tcp"  # or "rtu"
  tcp:
    address: "127.0.0.1:502"  # For TCP mode
  rtu:
    port: "COM1"              # For RTU mode
    baudrate: 9600            # Baud rate for RTU
    data_bits: 8              # Data bits
    parity: "N"               # Parity: N(None), E(Even), O(Odd)
    stop_bits: 1              # Stop bits

tasks:
  - name: "task_name"         # Name for identification
    slave_id: 1               # Modbus slave ID
    function: 3               # Modbus function code (1,2,3,4)
    address: 0                # Starting register address
    quantity: 10              # Number of registers to read
    scan_rate: 1000           # Polling interval in milliseconds
    base_address: 0           # Base address offset
    type: "signed"            # Data type interpretation
```

### Connection Modes

#### TCP Mode
```yaml
connection:
  mode: "tcp"
  tcp:
    address: "127.0.0.1:502"
```

#### RTU Mode
```yaml
connection:
  mode: "rtu"
  rtu:
    port: "/dev/ttyUSB0"      # Linux example
    # port: "COM1"           # Windows example
    baudrate: 9600
    data_bits: 8
    parity: "N"
    stop_bits: 1
```

### Available Task Types

The application supports different Modbus function codes:

- **Function 1**: Read Coils (discrete outputs)
- **Function 2**: Read Discrete Inputs
- **Function 3**: Read Holding Registers
- **Function 4**: Read Input Registers

### Supported Data Types

- `signed`: 16-bit signed integers
- `unsigned`: 16-bit unsigned integers
- `hex`: Hexadecimal representation of the value
- `binary`: Binary representation of the value
- `float_abcd`: 32-bit float with byte order ABCD
- `float_badc`: 32-bit float with byte order BADC
- `float_cdab`: 32-bit float with byte order CDAB
- `float_dcba`: 32-bit float with byte order DCBA

## Usage

1. Configure your Modbus connection and polling tasks in a config file
2. Run the application:
```bash
go run cmd/app/main.go
```

By default, the application will look for `config/config.yaml`. You can modify the main.go file to load a different configuration file path.

## API Endpoints

- **GET /**: Health check endpoint that returns a simple status message
- **GET /api/v1/data**: Returns all collected Modbus data in JSON format

### Example API Response

```json
{
  "task_name": [
    {
      "register": 0,
      "value": 1234,
      "type": "signed"
    },
    {
      "register": 1,
      "value": 5678,
      "type": "unsigned"
    }
  ]
}
```

### Echo Framework Features

The HTTP server is built with the Echo framework, which provides:

- **Logging Middleware**: Automatic request logging with details
- **Recovery Middleware**: Graceful recovery from panics
- **High Performance**: Optimized HTTP routing and handling
- **Structured Error Handling**: Consistent error responses
- **JSON Response Handling**: Built-in JSON serialization

## Examples

### Example 1: Poll Holding Registers as Signed Values

```yaml
tasks:
  - name: "holding_registers_signed"
    slave_id: 1
    function: 3
    address: 0
    quantity: 10
    scan_rate: 1000
    base_address: 0
    type: "signed"
```

### Example 2: Poll Coils

```yaml
tasks:
  - name: "coil_status"
    slave_id: 1
    function: 1
    address: 0
    quantity: 16
    scan_rate: 500
    base_address: 0
    type: "coil"
```

### Example 3: Read Float Values

```yaml
tasks:
  - name: "float_values"
    slave_id: 1
    function: 3
    address: 0
    quantity: 10  # Actually reads 5 float values (2 registers per float)
    scan_rate: 2000
    base_address: 0
    type: "float_abcd"
```

## Data Types in Depth

### Integer Types
- `signed`: Interprets the register value as a signed 16-bit integer (-32,768 to 32,767)
- `unsigned`: Interprets the register value as an unsigned 16-bit integer (0 to 65,535)

### String Representations
- `hex`: Returns the register value as a hexadecimal string (e.g., "0x1234")
- `binary`: Returns the register value as a 16-bit binary string (e.g., "0001001000110100")

### Float Types
Float types use two registers (32 bits total) and support different byte orderings:
- `float_abcd`: Standard order (MSB of first register, LSB of second register)
- `float_badc`: Swapped byte order for each register
- `float_cdab`: Swapped register order
- `float_dcba`: Reverse byte and register order

## Troubleshooting

### Common Issues

1. **Connection Problems:** Ensure Modbus device is connected and accessible
2. **Serial Port Access:** On Linux, you might need to add your user to the dialout group: `sudo usermod -a -G dialout $USER`
3. **Modbus Address Mismatch:** Verify that the slave ID and register addresses match your Modbus device configuration
4. **Timeout Issues:** Adjust the timeout settings in the poller.go file if needed

### Logging

The application logs errors to standard output. If polling fails for a task, it will log an error message with the task name and error details.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Development

To run the application in development mode:

```bash
go run cmd/app/main.go
```

### VS Code Debugging

The project includes a VS Code launch configuration in `.vscode/launch.json` that allows you to run and debug the application directly from VS Code with the proper working directory. The configuration is set to use `${workspaceFolder}` as the working directory to ensure proper config file loading.

### Echo Framework Development

The application uses Echo framework for HTTP handling. When developing:

- All routes are defined in `pkg/http-server/server.go`
- Middleware is applied globally (logging, recovery)
- Error handling is consistent across all endpoints
- Request/response context is managed by Echo

To run tests:
```bash
go test ./...
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Authors

- Original author of this Modbus to API gateway