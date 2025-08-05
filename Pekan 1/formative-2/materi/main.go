package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// variable & constant
	var text1 = "Hello world"
	variable2 := "ini variable 2"
	const judul = "Belajar golang constant"

	fmt.Println(judul)
	fmt.Println("Variable tanpa tipe data namun menggunakan key var: ", text1)
	fmt.Println("Variable tanpa tipe data dan tanpa key var: ", variable2)

	var iniInteger int32 = 34514
	var decimalNumber = 2.62

	fmt.Println("Ini tipe data integer dengan akses memori 32 byte: ", iniInteger)
	fmt.Printf("bilangan desimal: %f\n", decimalNumber)
	fmt.Printf("bilangan desimal: %.3f\n", decimalNumber)

	// boolean
	var exist bool = true
	fmt.Printf("exist? %t \n", exist)

	// String backtick
	// contoh 1
	const nama = "John Wick"
	var message = fmt.Sprintf(`Nama saya %s.
	Salam kenal.
	Mari belajar "Golang".`, nama)

	fmt.Println(message)

	// contoh 2
	var name = "John Doe"
	var age = "28"
	var sentence = `halo nama saya "` + name + `" dan berumur "` + age + `"`

	fmt.Println()
	fmt.Println(sentence)

	// Zero Value demonstration
	fmt.Println("\n=== ZERO VALUES ===")
	var emptyString string
	var emptyBool bool
	var emptyInt int
	var emptyFloat float64

	fmt.Printf("Zero value string: '%s'\n", emptyString)
	fmt.Printf("Zero value bool: %t\n", emptyBool)
	fmt.Printf("Zero value int: %d\n", emptyInt)
	fmt.Printf("Zero value float: %f\n", emptyFloat)

	// Type Casting/Conversion
	fmt.Println("\n=== TYPE CASTING ===")
	var floatNum float64 = float64(42)
	fmt.Printf("Integer 42 to float64: %f\n", floatNum)

	var originalFloat = 24.99
	var intNum int32 = int32(originalFloat)
	fmt.Printf("Float %.2f to int32: %d\n", originalFloat, intNum)

	var text = "Hello"
	var firstChar string = string(text[0])
	fmt.Printf("First character of '%s': %s\n", text, firstChar)

	// Package strings examples
	fmt.Println("\n=== PACKAGE STRINGS ===")

	// strings.Index()
	var index1 = strings.Index("ethan hunt", "ha")
	fmt.Printf("Index of 'ha' in 'ethan hunt': %d\n", index1)

	var index2 = strings.Index("ethan hunt", "n")
	fmt.Printf("Index of 'n' in 'ethan hunt': %d\n", index2)

	// strings.Replace()
	var banana = "banana"
	var newText1 = strings.Replace(banana, "a", "o", 1)
	fmt.Printf("Replace 1 'a' with 'o' in '%s': %s\n", banana, newText1)

	var newText2 = strings.Replace(banana, "a", "o", 2)
	fmt.Printf("Replace 2 'a' with 'o' in '%s': %s\n", banana, newText2)

	var newText3 = strings.Replace(banana, "a", "o", -1)
	fmt.Printf("Replace all 'a' with 'o' in '%s': %s\n", banana, newText3)

	// strings.Repeat()
	var repeated = strings.Repeat("na", 4)
	fmt.Printf("Repeat 'na' 4 times: %s\n", repeated)

	// strings.ToLower() and strings.ToUpper()
	var lowerStr = strings.ToLower("aLAy")
	fmt.Printf("ToLower 'aLAy': %s\n", lowerStr)

	var upperStr = strings.ToUpper("eat!")
	fmt.Printf("ToUpper 'eat!': %s\n", upperStr)

	// Package strconv examples
	fmt.Println("\n=== PACKAGE STRCONV ===")

	// strconv.Atoi()
	var numStr = "124"
	var num, err = strconv.Atoi(numStr)
	if err == nil {
		fmt.Printf("String '%s' to int: %d\n", numStr, num)
	}

	// strconv.Itoa()
	var number = 456
	var convertedStr = strconv.Itoa(number)
	fmt.Printf("Int %d to string: '%s'\n", number, convertedStr)

	// strconv.ParseInt()
	var binaryStr = "1010"
	var parsedInt, _ = strconv.ParseInt(binaryStr, 2, 8)
	fmt.Printf("Binary '%s' to decimal: %d\n", binaryStr, parsedInt)

	var decimalStr = "124"
	var parsedInt64, _ = strconv.ParseInt(decimalStr, 10, 64)
	fmt.Printf("String '%s' to int64: %d\n", decimalStr, parsedInt64)

	// strconv.FormatInt()
	var formatNum = int64(24)
	var octStr = strconv.FormatInt(formatNum, 8)
	fmt.Printf("Int64 %d to octal string: %s\n", formatNum, octStr)

	// strconv.ParseFloat()
	var floatStr = "24.12"
	var parsedFloat, _ = strconv.ParseFloat(floatStr, 32)
	fmt.Printf("String '%s' to float32: %f\n", floatStr, parsedFloat)

	// strconv.FormatFloat()
	var formatFloat = float64(24.12)
	var formattedStr = strconv.FormatFloat(formatFloat, 'f', 6, 64)
	fmt.Printf("Float64 %f to formatted string: %s\n", formatFloat, formattedStr)

	// strconv.ParseBool()
	var boolStr = "true"
	var parsedBool, _ = strconv.ParseBool(boolStr)
	fmt.Printf("String '%s' to bool: %t\n", boolStr, parsedBool)

	// strconv.FormatBool()
	var boolVal = false
	var boolToStr = strconv.FormatBool(boolVal)
	fmt.Printf("Bool %t to string: '%s'\n", boolVal, boolToStr)
}
