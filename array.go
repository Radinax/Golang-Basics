package main

import "fmt"

func Arrays() {
	// Append
	var jsDevs []string
	jsDevs = append(jsDevs, "Alice", "Bob", "Charlie")
	fmt.Println("JavaScript Developers:", jsDevs)

	// Fixed Size Array
	var fixedArray [3]string
	fixedArray[0] = "Dave"
	fixedArray[1] = "Eve"
	fixedArray[2] = "Frank"
	fmt.Println("Fixed Size Array:", fixedArray)

	// Multi-dimensional Array
	var matrix [2][2]int
	matrix[0][0] = 1
	matrix[0][1] = 2
	matrix[1][0] = 3
	matrix[1][1] = 4
	fmt.Println("Multi-dimensional Array:", matrix)

	// Array Literal
	literalArray := [3]string{"Grace", "Heidi", "Ivan"}
	fmt.Println("Array Literal:", literalArray)

	// Slicing
	numbers := []int{10, 20, 30, 40, 50}
	slice := numbers[2:3]
	fmt.Println("Sliced Array:", slice)

	// Iteration
	for i, v := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", i, v)
	}

	fmt.Println("Original Numbers:", numbers)
	numbers[2] = 99
	fmt.Println("Modified Numbers:", numbers)	
}