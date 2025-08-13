package main

import (
	"fmt"
	"math"
	"strings"
)

// ==================== Bagian 1: Interface Dasar ====================
type hitung interface {
	luas() float64
	keliling() float64
}

type lingkaran struct {
	diameter float64
}

func (l lingkaran) jariJari() float64 {
	return l.diameter / 2
}

func (l lingkaran) luas() float64 {
	return math.Pi * math.Pow(l.jariJari(), 2)
}

func (l lingkaran) keliling() float64 {
	return math.Pi * l.diameter
}

type persegi struct {
	sisi float64
}

func (p persegi) luas() float64 {
	return math.Pow(p.sisi, 2)
}

func (p persegi) keliling() float64 {
	return p.sisi * 4
}

// ==================== Bagian 2: Embedded Interface ====================
type hitung2d interface {
	luas() float64
	keliling() float64
}

type hitung3d interface {
	volume() float64
}

type hitungAll interface {
	hitung2d
	hitung3d
}

type kubus struct {
	sisi float64
}

func (k kubus) luas() float64 {
	return math.Pow(k.sisi, 2) * 6
}

func (k kubus) keliling() float64 {
	return k.sisi * 12
}

func (k kubus) volume() float64 {
	return math.Pow(k.sisi, 3)
}

// ==================== Bagian 3: Interface Kosong (interface{}) ====================
type person struct {
	name string
	age  int
}

func main() {
	// ==== Interface Dasar ====
	fmt.Println("=== Interface Dasar ===")
	var bangunDatar hitung

	bangunDatar = persegi{10.0}
	fmt.Println("===== persegi")
	fmt.Println("luas      :", bangunDatar.luas())
	fmt.Println("keliling  :", bangunDatar.keliling())

	bangunDatar = lingkaran{14.0}
	fmt.Println("===== lingkaran")
	fmt.Println("luas      :", bangunDatar.luas())
	fmt.Println("keliling  :", bangunDatar.keliling())
	fmt.Println("jari-jari :", bangunDatar.(lingkaran).jariJari()) // casting

	// ==== Embedded Interface ====
	fmt.Println("\n=== Embedded Interface ===")
	var bangunRuang hitungAll = kubus{4}
	fmt.Println("===== kubus")
	fmt.Println("luas      :", bangunRuang.luas())
	fmt.Println("keliling  :", bangunRuang.keliling())
	fmt.Println("volume    :", bangunRuang.volume())

	// ==== Interface Kosong ====
	fmt.Println("\n=== Interface Kosong ===")
	var secret interface{}

	// Menyimpan string
	secret = "ethan hunt"
	fmt.Println("String:", secret)

	// Menyimpan slice string
	secret = []string{"apple", "mango", "banana"}
	fmt.Println("Slice string:", secret)

	// Menyimpan angka
	secret = 12.4
	fmt.Println("Float:", secret)

	// ==== Type Assertion ====
	fmt.Println("\n=== Type Assertion ===")
	secret = 2
	number := secret.(int) * 10
	fmt.Println(secret, "multiplied by 10 is :", number)

	secret = []string{"apple", "mango", "banana"}
	fruits := strings.Join(secret.([]string), ", ")
	fmt.Println(fruits, "is my favorite fruits")

	// ==== Interface Kosong dengan Pointer ====
	fmt.Println("\n=== Interface Kosong dengan Pointer ===")
	var data interface{} = &person{name: "wick", age: 27}
	name := data.(*person).name
	fmt.Println("Nama dari struct pointer:", name)

	// ==================== Eksperimen ====================
	fmt.Println("\n=== Eksperimen ===")
	// 1. Array campuran di interface kosong
	var randomData interface{}
	randomData = []interface{}{123, "halo", true, 3.14}
	fmt.Println("Isi randomData:", randomData)

	// 2. Casting pakai if type switch
	fmt.Println("\nType Switch Test:")
	for _, val := range randomData.([]interface{}) {
		switch v := val.(type) {
		case int:
			fmt.Println("Integer ditemukan:", v, "x2 =", v*2)
		case string:
			fmt.Println("String ditemukan:", v, "upper:", strings.ToUpper(v))
		case bool:
			fmt.Println("Boolean ditemukan:", v)
		case float64:
			fmt.Println("Float ditemukan:", v)
		default:
			fmt.Println("Tipe tidak dikenal")
		}
	}

	// 3. Test interface untuk fungsi generik
	fmt.Println("\nFungsi generik printAll:")
	printAll([]interface{}{"apel", 42, 9.8, "mangga"})
}

// Fungsi generik dengan parameter slice of interface{}
func printAll(data []interface{}) {
	for i, v := range data {
		fmt.Printf("[%d] %v (type: %T)\n", i, v, v)
	}
}
