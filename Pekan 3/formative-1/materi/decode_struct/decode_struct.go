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
	jsonString := `{"Name": "john wick", "Age": 27}`
	jsonData := []byte(jsonString)

	var data User
	var data1 map[string]interface{}

	// decode ke struct
	err := json.Unmarshal(jsonData, &data)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	// decode ke map
	err = json.Unmarshal(jsonData, &data1)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("struct :", data.FullName, data.Age)
	fmt.Println("map    :", data1["Name"], data1["Age"])
}
