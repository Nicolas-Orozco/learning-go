package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty name")
	}
	message := fmt.Sprintf(randomFormat(), name)
	return message, nil
}

func randomFormat() string {
	formats := []string{
		"Hi, %v. Welcome",
		"Great to see you, %v!",
		"Hail, %v! Well met!",
	}
	return formats[rand.Intn(len(formats))]
}

func main() {
	log.SetPrefix("greetings: ")
	log.SetFlags(0)
	message, err := Hello("Nico")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)
}
