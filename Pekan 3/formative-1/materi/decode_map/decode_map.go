package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var data1 map[string]interface{}
	var data2 interface{}
	var temp interface{}

	jsonString := `{"Name": "john wick", "Age": 27}`
	json.Unmarshal([]byte(jsonString), &data1)
	json.Unmarshal([]byte(jsonString), &data2)

	fmt.Println("map :", data1)
	fmt.Println("interface :", data2)

	temp = data2
	// type assertion
	decoded := temp.(map[string]interface{})
	fmt.Println("Name:", decoded["Name"])
	fmt.Println("Age:", decoded["Age"])
}
