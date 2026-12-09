package main

import (
	"errors"
	"fmt"
	"log"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty name")
	}
	message := fmt.Sprintf("Hi, %v. Welcome!", name)
	return message, nil
}

func main() {
	message, err := Hello("")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)
}
