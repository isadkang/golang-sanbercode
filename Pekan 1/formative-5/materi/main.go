package main

import "fmt"

//  ini juga udah jadi function sih, tapi ini function utama
func main() {

	title("from function")
	
	//langsung panggil didalam print
	fmt.Println(introduction("John"))

	// menggunakan variabel
	result := introduction("Doe")
	fmt.Println(result)

	// function as value
	secondResult := introduction
	fmt.Println(secondResult("Jack"))

}

func introduction(name string) string {
	return "Hello My Name Is " + name
}

// ini fungsi dengan parameter
func title(text string) {
	fmt.Println(text)
}
