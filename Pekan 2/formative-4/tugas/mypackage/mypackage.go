package mypackage

import (
	"fmt"
	"math"
	"strings"
)

// ==================== Bagian 1: Interface Dasar ====================
type Hitung interface {
	Luas() float64
	Keliling() float64
}

type Lingkaran struct {
	Diameter float64
}

func (l Lingkaran) JariJari() float64 {
	return l.Diameter / 2
}

func (l Lingkaran) Luas() float64 {
	return math.Pi * math.Pow(l.JariJari(), 2)
}

func (l Lingkaran) Keliling() float64 {
	return math.Pi * l.Diameter
}

type Persegi struct {
	Sisi float64
}

func (p Persegi) Luas() float64 {
	return math.Pow(p.Sisi, 2)
}

func (p Persegi) Keliling() float64 {
	return p.Sisi * 4
}

// ==================== Bagian 2: Embedded Interface ====================
type Hitung2D interface {
	Luas() float64
	Keliling() float64
}

type Hitung3D interface {
	Volume() float64
}

type HitungAll interface {
	Hitung2D
	Hitung3D
}

type Kubus struct {
	Sisi float64
}

func (k Kubus) Luas() float64 {
	return math.Pow(k.Sisi, 2) * 6
}

func (k Kubus) Keliling() float64 {
	return k.Sisi * 12
}

func (k Kubus) Volume() float64 {
	return math.Pow(k.Sisi, 3)
}

// ==================== Bagian 3: Interface Kosong (interface{}) ====================
type Person struct {
	Name string
	Age  int
}

// Fungsi generik dengan parameter slice of interface{}
func PrintAll(data []interface{}) {
	for i, v := range data {
		fmt.Printf("[%d] %v (type: %T)\n", i, v, v)
	}
}

// Fungsi bantu untuk type switch (biar bisa dipanggil dari main)
func TypeSwitchTest(randomData []interface{}) {
	for _, val := range randomData {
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
}
