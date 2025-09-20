package main

import "fmt"

type User struct {
	Name string
	Email string
	Age int
}

// Equivalent to function Greet(u:User): string {}
func (u User) Greet() string {
	return fmt.Sprintf("Hello, my name is %s and I am %d years old.", u.Name, u.Age)
}

// Modifies the User instance with * pointer receiver
func (u *User) Birthday() {
	u.Age++
}

func Objects() {
	// Equivalent to new User()
	user1 := User{
		Name: "Alice",
		Email: "alice@team.com",
		Age: 30,
	}

	// We can also to positional
	user2 := User{"Bob", "bob@team.com", 25}

	fmt.Println(user1)
	fmt.Println(user1.Name)
	fmt.Println(user2)

	// Calling method Greet
	fmt.Println(user1.Greet())
	fmt.Println(user2.Greet())

	// Birthday edit
	user1.Birthday()
	fmt.Println("After birthday", user1.Greet())
}