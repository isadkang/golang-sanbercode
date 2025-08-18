package library

import "fmt"

// Exported (Public)
func SayHello(name string) {
	fmt.Println("hello")
	introduce(name) // panggil fungsi private
}

// Unexported (Private)
func introduce(name string) {
	fmt.Println("nama saya", name)
}

// Contoh variabel global dengan init
var DatabaseConnection string

func init() {
	DatabaseConnection = "MySQL"
	fmt.Println("Melakukan init dari package library")
}
