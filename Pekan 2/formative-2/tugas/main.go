package main

import (
	"fmt"
)

// ---------------- Soal 1 ----------------
type Mahasiswa struct {
	Nama string
	NIM  string
	Usia int
}

// ---------------- Soal 2 ----------------
type segitiga struct {
	alas, tinggi int
}

type persegi struct {
	sisi int
}

type persegiPanjang struct {
	panjang, lebar int
}

func (s segitiga) luas() float64 {
	return 0.5 * float64(s.alas) * float64(s.tinggi)
}

func (p persegi) luas() int {
	return p.sisi * p.sisi
}

func (pp persegiPanjang) luas() int {
	return pp.panjang * pp.lebar
}

// ---------------- Soal 3 ----------------
type phone struct {
	name, brand string
	year        int
	colors      []string
}

func (p *phone) tambahWarna(warna string) {
	p.colors = append(p.colors, warna)
}

// ---------------- Soal 4 ----------------
type movie struct {
	title   string
	duration int
	genre   string
	year    int
}

func tambahDataFilm(title string, duration int, genre string, year int, dataFilm *[]movie) {
	*dataFilm = append(*dataFilm, movie{
		title:    title,
		duration: duration,
		genre:    genre,
		year:     year,
	})
}

// ---------------- Soal 5 ----------------
type Hewan interface {
	Suara() string
}

type Kucing struct{}

func (Kucing) Suara() string {
	return "Meong!"
}

type Anjing struct{}

func (Anjing) Suara() string {
	return "Guk Guk!"
}

// ---------------- Main ----------------
func main() {
	// Soal 1
	fmt.Println("=== Soal 1 ===")
	mhs := Mahasiswa{
		Nama: "Irsyad",
		NIM:  "123456",
		Usia: 21,
	}
	fmt.Println("Nama :", mhs.Nama)
	fmt.Println("NIM  :", mhs.NIM)
	fmt.Println("Usia :", mhs.Usia)

	// Soal 2
	fmt.Println("\n=== Soal 2 ===")
	sgt := segitiga{alas: 10, tinggi: 5}
	psg := persegi{sisi: 4}
	ppg := persegiPanjang{panjang: 8, lebar: 3}

	fmt.Println("Luas Segitiga       :", sgt.luas())
	fmt.Println("Luas Persegi        :", psg.luas())
	fmt.Println("Luas Persegi Panjang:", ppg.luas())

	// Soal 3
	fmt.Println("\n=== Soal 3 ===")
	hp := phone{name: "Galaxy S20", brand: "Samsung", year: 2020}
	hp.tambahWarna("Hitam")
	hp.tambahWarna("Putih")
	hp.tambahWarna("Biru")
	fmt.Println("Phone :", hp.name, "| Brand:", hp.brand, "| Year:", hp.year, "| Colors:", hp.colors)

	// Soal 4
	fmt.Println("\n=== Soal 4 ===")
	var dataFilm = []movie{}
	tambahDataFilm("LOTR", 120, "action", 1999, &dataFilm)
	tambahDataFilm("avenger", 120, "action", 2019, &dataFilm)
	tambahDataFilm("spiderman", 120, "action", 2004, &dataFilm)
	tambahDataFilm("juon", 120, "horror", 2004, &dataFilm)

	for i, film := range dataFilm {
		fmt.Printf("%d. Title: %s\n", i+1, film.title)
		fmt.Printf("   Genre: %s\n", film.genre)
		fmt.Printf("   Duration: %d\n", film.duration)
		fmt.Printf("   Year: %d\n", film.year)
	}

	// Soal 5
	fmt.Println("\n=== Soal 5 ===")
	var h Hewan

	h = Kucing{}
	fmt.Println("Kucing:", h.Suara())

	h = Anjing{}
	fmt.Println("Anjing:", h.Suara())
}
