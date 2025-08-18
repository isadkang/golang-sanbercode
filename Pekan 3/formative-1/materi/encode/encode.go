package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	FullName string `json:"Name"`
	Age      int
}

func main() {
	var object = []User{
		{"john wick", 27},
		{"ethan hunt", 32},
	}

	// encode ke JSON string
	jsonData, err := json.Marshal(object)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println(string(jsonData))
}
