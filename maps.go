package main

import "fmt"

func checkExistence(m map[string]int, key string) {
	if value, exists := m[key]; exists {
		fmt.Printf("%s exists with value %d\n", key, value)
	} else {
		fmt.Printf("%s does not exist\n", key)
	}
}

func addEntry(m map[string]int, key string, value int) {
	m[key] = value
	fmt.Printf("Added %s with value %d\n", key, value)
}

func accessEntry(m map[string]int, key string) int {
	return m[key]
}

func average(m map[string]int) float64 {
	total := 0
	for _, v := range m {
		total += v
	}
	return float64(total) / float64(len(m))
}

func Maps() {
	// map: map[keyType]valueType
	scores := map[string]int{
		"Alice": 90,
		"Bob":   85,
	}
	fmt.Println("Initial Scores:", scores)

	// Adding new
	addEntry(scores, "Diana", 92)
	fmt.Println("Scores:", scores)

	// Accessing specific score
	aliceScore := accessEntry(scores, "Alice")
	fmt.Println("Alice's Score:", aliceScore)

	// Checking existence
	checkExistence(scores, "Eve")

	// Deleteing entry
	delete(scores, "Bob")
	fmt.Println("After Deleting Bob:", scores)

	// Iterating over map
	for name, score := range scores {
		fmt.Printf("%s, %d\n", name, score)
	}

	addEntry(scores, "Adrian", 100)

	// Average score
	avg := average(scores)
	fmt.Printf("Average Score: %.2f\n", avg)
}