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
	var data []User

	jsonString := `[{"Name":"john wick","Age":27},{"Name":"ethan hunt","Age":32}]`
	json.Unmarshal([]byte(jsonString), &data)

	for i, v := range data {
		fmt.Printf("user %d : %s (%d)\n", i+1, v.FullName, v.Age)
	}
}
