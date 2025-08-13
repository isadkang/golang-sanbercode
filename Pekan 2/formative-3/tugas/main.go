package main

import (
	"fmt"
	"math"
	"strings"
)

//
// ====================== Soal 1 ======================
//

type segitigaSamaSisi struct {
	alas, tinggi int
}

type persegiPanjang struct {
	panjang, lebar int
}

type tabung struct {
	jariJari, tinggi float64
}

type balok struct {
	panjang, lebar, tinggi int
}

type hitungBangunDatar interface {
	luas() int
	keliling() int
}

type hitungBangunRuang interface {
	volume() float64
	luasPermukaan() float64
}

// Implementasi untuk segitigaSamaSisi
func (s segitigaSamaSisi) luas() int {
	return (s.alas * s.tinggi) / 2
}
func (s segitigaSamaSisi) keliling() int {
	return s.alas * 3
}

// Implementasi untuk persegiPanjang
func (p persegiPanjang) luas() int {
	return p.panjang * p.lebar
}
func (p persegiPanjang) keliling() int {
	return 2 * (p.panjang + p.lebar)
}

// Implementasi untuk tabung
func (t tabung) volume() float64 {
	return math.Pi * math.Pow(t.jariJari, 2) * t.tinggi
}
func (t tabung) luasPermukaan() float64 {
	return 2 * math.Pi * t.jariJari * (t.jariJari + t.tinggi)
}

// Implementasi untuk balok
func (b balok) volume() float64 {
	return float64(b.panjang * b.lebar * b.tinggi)
}
func (b balok) luasPermukaan() float64 {
	return 2 * float64((b.panjang*b.lebar)+(b.panjang*b.tinggi)+(b.lebar*b.tinggi))
}

//
// ====================== Soal 2 ======================
//

type phone struct {
	name, brand string
	year        int
	colors      []string
}

type infoPhone interface {
	tampilData()
}

func (p phone) tampilData() {
	fmt.Printf("Phone: %s\nBrand: %s\nYear: %d\nColors: %s\n",
		p.name, p.brand, p.year, strings.Join(p.colors, ", "))
}

//
// ====================== Soal 3 ======================
//

func luasPersegi(sisi int, tampilkanKalimat bool) interface{} {
	if sisi == 0 && tampilkanKalimat {
		return "Maaf anda belum menginput sisi dari persegi"
	}
	if sisi == 0 && !tampilkanKalimat {
		return nil
	}
	luas := sisi * sisi
	if tampilkanKalimat {
		return fmt.Sprintf("luas persegi dengan sisi %d cm adalah %d cm", sisi, luas)
	}
	return luas
}

//
// ====================== Soal 4 ======================
//

func main() {
	// Soal 1
	fmt.Println("=== Soal 1 ===")
	var bd1 hitungBangunDatar = segitigaSamaSisi{alas: 10, tinggi: 8}
	fmt.Println("Segitiga Sama Sisi - Luas:", bd1.luas(), "Keliling:", bd1.keliling())

	var bd2 hitungBangunDatar = persegiPanjang{panjang: 12, lebar: 6}
	fmt.Println("Persegi Panjang - Luas:", bd2.luas(), "Keliling:", bd2.keliling())

	var br1 hitungBangunRuang = tabung{jariJari: 7, tinggi: 10}
	fmt.Println("Tabung - Volume:", br1.volume(), "Luas Permukaan:", br1.luasPermukaan())

	var br2 hitungBangunRuang = balok{panjang: 4, lebar: 3, tinggi: 5}
	fmt.Println("Balok - Volume:", br2.volume(), "Luas Permukaan:", br2.luasPermukaan())

	// Soal 2
	fmt.Println("\n=== Soal 2 ===")
	var hp infoPhone = phone{
		name:   "iPhone 14",
		brand:  "Apple",
		year:   2022,
		colors: []string{"Hitam", "Putih", "Emas"},
	}
	hp.tampilData()

	// Soal 3
	fmt.Println("\n=== Soal 3 ===")
	fmt.Println(luasPersegi(4, true))
	fmt.Println(luasPersegi(8, false))
	fmt.Println(luasPersegi(0, true))
	fmt.Println(luasPersegi(0, false))

	// Soal 4
	fmt.Println("\n=== Soal 4 ===")
	var prefix interface{} = "hasil penjumlahan dari "
	var kumpulanAngkaPertama interface{} = []int{6, 8}
	var kumpulanAngkaKedua interface{} = []int{12, 14}

	angka1 := kumpulanAngkaPertama.([]int)
	angka2 := kumpulanAngkaKedua.([]int)

	total := 0
	var allNumbers []string

	for _, n := range angka1 {
		total += n
		allNumbers = append(allNumbers, fmt.Sprintf("%d", n))
	}
	for _, n := range angka2 {
		total += n
		allNumbers = append(allNumbers, fmt.Sprintf("%d", n))
	}

	fmt.Printf("%s%s = %d\n", prefix.(string), strings.Join(allNumbers, " + "), total)
}
