package main

import (
	"fmt"
	"tugas/mypackage"
)

func main() {
	// soal 1 - Interface Dasar
	fmt.Println("=== Interface Dasar ===")
	var bangunDatar mypackage.Hitung

	bangunDatar = mypackage.Persegi{Sisi: 10.0}
	fmt.Println("===== persegi")
	fmt.Println("luas      :", bangunDatar.Luas())
	fmt.Println("keliling  :", bangunDatar.Keliling())

	bangunDatar = mypackage.Lingkaran{Diameter: 14.0}
	fmt.Println("===== lingkaran")
	fmt.Println("luas      :", bangunDatar.Luas())
	fmt.Println("keliling  :", bangunDatar.Keliling())
	fmt.Println("jari-jari :", bangunDatar.(mypackage.Lingkaran).JariJari())

	// soal 2 - Embedded Interface
	fmt.Println("\n=== Embedded Interface ===")
	var bangunRuang mypackage.HitungAll = mypackage.Kubus{Sisi: 4}
	fmt.Println("===== kubus")
	fmt.Println("luas      :", bangunRuang.Luas())
	fmt.Println("keliling  :", bangunRuang.Keliling())
	fmt.Println("volume    :", bangunRuang.Volume())

	// soal 3 - Interface Kosong
	fmt.Println("\n=== Interface Kosong ===")
	var secret interface{}

	secret = "ethan hunt"
	fmt.Println("String:", secret)

	secret = []string{"apple", "mango", "banana"}
	fmt.Println("Slice string:", secret)

	secret = 12.4
	fmt.Println("Float:", secret)

	// soal 4 - Type Assertion
	fmt.Println("\n=== Type Assertion ===")
	secret = 2
	number := secret.(int) * 10
	fmt.Println(secret, "multiplied by 10 is :", number)

	secret = []string{"apple", "mango", "banana"}
	fruits := fmt.Sprint(secret.([]string))
	fmt.Println("Fruits:", fruits)

	// soal 5 - Interface Kosong dengan Pointer
	fmt.Println("\n=== Interface Kosong dengan Pointer ===")
	var data interface{} = &mypackage.Person{Name: "wick", Age: 27}
	name := data.(*mypackage.Person).Name
	fmt.Println("Nama dari struct pointer:", name)

	// soal 6 - Eksperimen
	fmt.Println("\n=== Eksperimen ===")
	randomData := []interface{}{123, "halo", true, 3.14}
	fmt.Println("Isi randomData:", randomData)

	fmt.Println("\nType Switch Test:")
	mypackage.TypeSwitchTest(randomData)

	fmt.Println("\nFungsi generik printAll:")
	mypackage.PrintAll([]interface{}{"apel", 42, 9.8, "mangga"})
}
