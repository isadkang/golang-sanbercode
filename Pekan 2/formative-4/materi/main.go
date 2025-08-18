package main

import (
	"fmt"

	// 1. Import biasa
	"materi/library"

	// 2. Import dengan prefix titik (hilangkan komen untuk coba)
	// . "belajar-golang-level-akses/library"

	// 3. Import dengan alias
	// f "fmt"

	// 4. Import hanya untuk init (hilangkan komen untuk coba)
	// _ "belajar-golang-level-akses/library"
)

func main() {

	// ---- 1. Akses fungsi exported dan private lewat SayHello ----
	library.SayHello("john")

	// ---- 2. Kalau pakai prefix titik ----
	// SayHello("john")

	// ---- 3. Kalau pakai alias fmt ----
	// f.Println("Hello World pakai alias!")

	// ---- 4. Akses properti lain dalam package sama (partial.go) ----
	sayHello("irsyad")

	// ---- 5. Akses variabel global dengan init ----
	fmt.Println("Database Connection:", library.DatabaseConnection)
}
