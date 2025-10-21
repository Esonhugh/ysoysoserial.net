# SecWhiteSay/YsoYsoSerial.net .NET Deserialization Payload Generator in Go

This project is a Go language implementation of a .NET deserialization payload generator, inspired by the structure and logic of a similar Ruby-based utility. It provides tools to construct and format NRBF (Nerocros-Readable Binary Format) streams for generating gadget chains used in .NET deserialization exploits.

## Project Structure

The project is organized into several packages:

- `main.go`: An example application demonstrating how to use the library.
- `dotnet/`: The main package that orchestrates the payload generation.
- `dotnet/common/`: Contains common utility functions, such as 7-bit integer encoding.
- `dotnet/types/`: Defines the core data structures and enums of the NRBF format, such as records, classes, and primitive types.
- `dotnet/formatters/`: Implements formatters like `BinaryFormatter` and `SoapFormatter` to wrap the serialized data.
- `dotnet/gadgetchains/`: Intended to contain the logic for generating specific gadget chains (e.g., `TextFormattingRunProperties`).

## How to Use

1.  **Prerequisites**: Ensure you have Go installed on your system.

2.  **Tidy Dependencies**: Navigate to the project root and run the following command to download the necessary dependencies:
    ```bash
    go mod tidy
    ```

3.  **Run the Example**: To see an example of payload generation, run the `main.go` file:
    ```bash
    go run main.go
    ```
    This will generate a `SoapFormatter` payload for the `TextFormattingRunProperties` gadget chain (currently a placeholder) and print it to the console.

## Library Usage

To use this library in your own project, import the `dotnet_serialize/dotnet` package and call the `Generate` function:

```go
package main

import (
    "fmt"
	"log"
    
    "github.com/secwhitesay/ysoysoserial.net/dotnet"
    "github.com/secwhitesay/ysoysoserial.net/dotnet/formatters"
    "github.com/secwhitesay/ysoysoserial.net/dotnet/gadgetchains"
)

func main() {
    // Generate a payload for the 'ls -al' command using the
    // TextFormattingRunProperties gadget chain and SoapFormatter.
    payload, err := dotnet.Generate("ls -al", gadgetchains.TextFormattingRunProperties, formatters.SoapFormatter)
    if err != nil {
        log.Fatalf("Error generating payload: %v", err)
    }
    fmt.Println(string(payload))
}
```

### Note

This implementation provides a functional framework for generating .NET deserialization payloads, closely mirroring the original Ruby implementation. The core data structures, formatters, and the `TextFormattingRunProperties` gadget chain have been implemented to produce an output consistent with the reference code.

Further work could include implementing the remaining gadget chains and formatters (`JsonNetFormatter`, `LosFormatter`, etc.) and adding more comprehensive error handling and tests.
