package main

import (
	"fmt"

	"log"

	"greetings/greetings"
)

func main() {
	log.SetPrefix("Logging main:")
	log.SetFlags(0)

	message, err := greetings.Hi("Alice")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(message)

	fmt.Println("Testing multiple hellos:")
	names := []string{"Alice", "Bob", "Charlie"}
	messages, err := greetings.ListHis(names)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("First hi is: '%v'\n", messages["Alice"])
	fmt.Println(messages)

}
