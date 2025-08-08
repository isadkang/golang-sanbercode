// main.go
package main

import (
	"fmt"
	"strings"
	"math/big"
)

// Soal 1: Fungsi perkenalan
func perkenalan(nama, jenisKelamin, pekerjaan, umur string) string {
	if jenisKelamin == "laki-laki" {
		return fmt.Sprintf("Pak %s adalah seorang %s yang berusia %s tahun", nama, pekerjaan, umur)
	} else if jenisKelamin == "perempuan" {
		return fmt.Sprintf("Bu %s adalah seorang %s yang berusia %s tahun", nama, pekerjaan, umur)
	}
	return "Data tidak valid"
}

// Soal 2: Fungsi variadic buah favorit
func buahFavorit(nama string, buah ...string) string {
	listBuah := strings.Join(buah, "\", \"")
	return fmt.Sprintf("Halo, nama saya %s dan buah favorit saya adalah \"%s\"", nama, listBuah)
}

// Soal 3: Closure untuk tambah data film
var daftarFilm = []map[string]string{}

func main() {

	// Soal kemarin
	fmt.Println("\n--- Soal Kemarin ---")
	panjang := 12
	lebar := 4
	tinggi := 8

	luas := luasPersegiPanjang(panjang, lebar)
	keliling := kelilingPersegiPanjang(panjang, lebar)
	volume := volumeBalok(panjang, lebar, tinggi)

	fmt.Println(luas)     // Output: 48
	fmt.Println(keliling) // Output: 32
	fmt.Println(volume)   // Output: 384

	// Soal 1
	fmt.Println("--- Soal 1 ---")
	john := perkenalan("John", "laki-laki", "penulis", "30")
	fmt.Println(john)

	sarah := perkenalan("Sarah", "perempuan", "model", "28")
	fmt.Println(sarah)

	// Soal 2
	fmt.Println("\n--- Soal 2 ---")
	var buah = []string{"semangka", "jeruk", "melon", "pepaya"}
	var favoritJohn = buahFavorit("John", buah...)
	fmt.Println(favoritJohn)

	// Soal 3
	fmt.Println("\n--- Soal 3 ---")

	tambahFilm := func(judul, durasi, genre, tahun string) {
		film := map[string]string{
			"Judul":  judul,
			"Durasi": durasi,
			"Genre":  genre,
			"Tahun":  tahun,
		}
		daftarFilm = append(daftarFilm, film)
	}

	tambahFilm("LOTR", "2 jam", "action", "1999")
	tambahFilm("Avenger", "2 jam", "action", "2019")
	tambahFilm("Spiderman", "2 jam", "action", "2004")
	tambahFilm("Juon", "2 jam", "horror", "2004")

	for i, film := range daftarFilm {
		fmt.Printf("Film ke-%d:\n", i+1)
		for key, value := range film {
			fmt.Printf("  %s: %s\n", key, value)
		}
	}

	// Soal 4
	fmt.Println("\n--- Soal 4 ---")
	fmt.Println("5! =", faktorial(5))
	fmt.Println("7! =", faktorial(7))
	fmt.Println("50! =", faktorial(50))
}

func luasPersegiPanjang(panjang, lebar int) int {
	return panjang * lebar
}

func kelilingPersegiPanjang(panjang, lebar int) int {
	return 2 * (panjang + lebar)
}

func volumeBalok(panjang, lebar, tinggi int) int {
	return panjang * lebar * tinggi
}

// Soal 4: Fungsi faktorial 
func faktorial(n int64) *big.Int {
	hasil := big.NewInt(1)

	for i := int64(2); i <= n; i++ {
		hasil.Mul(hasil, big.NewInt(i))
	}

	return hasil
}
