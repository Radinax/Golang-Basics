# Go Basics Project

This project is a collection of Go programming language examples demonstrating fundamental concepts and features. It serves as a learning resource for beginners to understand basic Go syntax, data structures, functions, and object-oriented programming concepts in Go.

## Project Structure

- `main.go`: The entry point of the application. It calls various functions to demonstrate different Go features.
- `hello.go`: Demonstrates basic variable declarations, data types, and printing output.
- `array.go`: Covers arrays, slices, appending elements, multi-dimensional arrays, array literals, slicing, and iteration.
- `functions.go`: Shows function definitions, parameters, return values, error handling, variadic functions, switch statements, and conditional logic.
- `maps.go`: Illustrates map data structures, including creation, adding entries, accessing values, checking existence, deletion, iteration, and custom functions operating on maps.
- `objects.go`: Demonstrates structs (Go's equivalent to objects), methods, and pointer receivers for modifying struct instances.
- `go.mod`: Defines the Go module with name "hello" and specifies Go version 1.25.1.

## Features Demonstrated

### Variables and Printing

- Variable declarations with explicit types (`var name string`)
- Short variable declarations (`:=`)
- Different data types: string, int, bool
- Formatted printing with `fmt.Printf`

### Arrays and Slices

- Dynamic slices with `append`
- Fixed-size arrays
- Multi-dimensional arrays
- Array literals
- Slicing operations
- Range-based iteration

### Functions

- Basic function definitions with parameters and return values
- Error handling with multiple return values
- Variadic functions (accepting variable number of arguments)
- Control flow: switch statements and if-else chains

### Maps (Dictionaries)

- Map creation and initialization
- Adding and accessing entries
- Checking key existence
- Deleting entries
- Iterating over maps
- Custom functions operating on maps (e.g., calculating averages)

### Structs and Methods

- Defining custom types with structs
- Creating struct instances
- Methods on structs
- Pointer receivers for modifying struct fields

## How to Run

1. Ensure you have Go installed (version 1.25.1 or compatible).
2. Clone or download this project.
3. Navigate to the project directory.
4. Run the following command:

```bash
go run .
```

This will execute `main.go` and demonstrate the various Go concepts implemented in the project.

## Current Execution

The `main.go` file currently calls the `Functions()` function, which demonstrates:

- Basic arithmetic operations
- Division with error handling
- Variadic function usage
- Switch statements
- If-else conditional logic

To explore other features, uncomment the respective function calls in `main.go`:

- `helloWorld()`: Basic variables and printing
- `Arrays()`: Array and slice operations
- `Objects()`: Structs and methods
- `Maps()`: Map data structure operations

## Learning Outcomes

By studying this project, you'll learn:

- Go's syntax and basic constructs
- Memory management concepts (slices vs arrays)
- Error handling patterns
- Functional programming elements
- Object-oriented programming in Go using structs and methods
- Map data structures for key-value storage

This project provides a solid foundation for understanding Go programming fundamentals and can serve as a reference for common Go patterns and idioms.
