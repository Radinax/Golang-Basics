package main

import "fmt"

func helloWorld() {
	var name string = "Alice"
	var age int = 30

	city := "New York"
	isSenior := true

	fmt.Printf("Name: %s, Age: %d, City: %q, Is Senior: %t\n", name, age, city, isSenior)
	fmt.Println("Hello, World!")
}