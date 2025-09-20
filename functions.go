package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func divide(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

func sums(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

func Functions() {
	// Simple addition
	result := add(10, 5)
	fmt.Println("Addition:", result)

	// Division with error handling
	quotient, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Division:", quotient)
	}

	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Variadic function
	total := sums(1, 2, 3, 4, 5)
	fmt.Println("Sum:", total)

	// Variadic with slice
	nums := []int{6, 7, 8}
	total = sums(nums...)
	fmt.Println("Sum with slice:", total)

	fmt.Println("-----")

	// Switch statement
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Start of the work week")
	case "Friday":
		fmt.Println("End of the work week")
	default:
		fmt.Println("Midweek day")
	}
	fmt.Println("-----")
	// If-else statement
	age := 20
	if age < 18 {
		fmt.Println("Minor")
	} else if age >= 18 && age < 65 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Senior")
	}
}