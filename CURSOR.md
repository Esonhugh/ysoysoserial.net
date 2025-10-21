# Project: Dotnet Deserialization Payload Generator in Go

## General Instructions

- When you generate new Go Code, follow the existing coding style.
- Ensure all new code functions has unit tests with at least 80% coverage.
- Write clear and concise comments for all functions and methods.
- Analyze the existing code structure and maintain consistency in naming conventions and file organization under the `dotnet/` directory and `ruby/` directory.
- `dotnet/` directory should contain all core logic related to .NET serialization and u need to complete it.
- `ruby/` directory contains ruby codes for you to refer to when implementing the Go code.
- Ensure the Go implementation produces output identical to the Ruby implementation for the same inputs.
- Ensure the Go package is named `dotnet_serialize`.
- Ensure the Go implementation supports generating payloads for different commands and parameters, matching the Ruby implementation's behavior.
- Ensure the Go implementation does not modify any Ruby code.
- Ensure the Go implementation includes interfaces where appropriate, such as a `Formatter` interface for different serialization formats.
- Don't put too many outputs in context, keep them in minimal, or it will waste too many tokens. for example: read all command outputs, or read all file contents in go test.
- When u access files under project root, use relative path instead of absolute path.
- If it's necessary, you can create ruby test and run it to find out why and where the golang implementation is different from ruby implementation.

## Coding Style

- Use 4 spaces for indentation.
- If introducing new interfaces will increase the complexity of the code, avoid using interfaces!
- Prefix interface names with `I` (for example, `IUserService`).
- Use less any/interface{} in function signatures, prefer concrete types or generics where possible.
- Use `error` as the last return value in functions that can fail.
- Enum package should have type name as prefix for enum values, e.g., `BinaryType_String` instead of just `String`, `PrimitiveType_String` instead of just `String`
> for example: 
> ```go
> type BinaryTypeEnum int
>
> const (
>     BinaryType_Primitive BinaryTypeEnum = 0
> )
> ```
- If you need to read command line outputs, auto trim it without any extra spaces or new lines.

## Specific Instructions

- Implement the `TextFormattingRunProperties` gadget chain in Go, ensuring it matches the Ruby implementation's functionality.
- Implement the `BinaryFormatter` and `SoapFormatter` formatters in Go, ensuring they
  conform to a common `Formatter` interface.
- Ensure the `Generate` function in the `dotnet` package can accept parameters for different
  gadget chains and formatters, similar to the Ruby implementation.
- Ensure the `main.go` file demonstrates how to use the library to generate a payload for a specific command using the `TextFormattingRunProperties` gadget chain and `SoapFormatter`.
- Ensure the `common` package includes utility functions for 7-bit integer encoding, as referenced in the Ruby code.
- Ensure the `types` package defines all necessary data structures and enums for NRBF serialization, as referenced in the Ruby code.
- Ensure the Go implementation includes error handling and logging where appropriate.
- Ensure the Go implementation includes a `go.mod` file for dependency management.
- Ensure the Go implementation includes a `README.md` file with instructions on how to use the library, similar to the provided README snippet.
- Implement all gadget chains and formatters mentioned in the ruby code, even if they are placeholders, to ensure the structure is complete.
- adding README.md file explaining how to use the library, library design details and library structure.
- writing a difference analysis between ruby implementation and go implementation, which can explain why the difference exists.