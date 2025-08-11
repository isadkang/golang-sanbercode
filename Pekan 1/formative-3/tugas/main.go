package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Soal 1")

	kalimat := "halo halo bandung"
	angka := 2021

	kalimatBaru := strings.ReplaceAll(kalimat, "halo", "hi")

	output := fmt.Sprintf("\"%s\" - %d", kalimatBaru, angka)

	fmt.Println(output)

	fmt.Println("=========================")

	fmt.Println("Soal 2")

	var nilaiJohn = 80
	var nilaiDoe = 50

	// Cek indeks nilaiJohn
	var indeksJohn string
	if nilaiJohn >= 80 {
		indeksJohn = "A"
	} else if nilaiJohn >= 70 {
		indeksJohn = "B"
	} else if nilaiJohn >= 60 {
		indeksJohn = "C"
	} else if nilaiJohn >= 50 {
		indeksJohn = "D"
	} else {
		indeksJohn = "E"
	}

	// Cek indeks nilaiDoe
	var indeksDoe string
	if nilaiDoe >= 80 {
		indeksDoe = "A"
	} else if nilaiDoe >= 70 {
		indeksDoe = "B"
	} else if nilaiDoe >= 60 {
		indeksDoe = "C"
	} else if nilaiDoe >= 50 {
		indeksDoe = "D"
	} else {
		indeksDoe = "E"
	}

	// Tampilkan hasil
	fmt.Println("Indeks nilai John:", indeksJohn)
	fmt.Println("Indeks nilai Doe:", indeksDoe)

	fmt.Println("=========================")
	fmt.Println("Soal 3")

	var tanggal = 17
	var bulan = 8
	var tahun = 1945

	var namaBulan string

	switch bulan {
	case 1:
		namaBulan = "Januari"
	case 2:
		namaBulan = "Februari"
	case 3:
		namaBulan = "Maret"
	case 4:
		namaBulan = "April"
	case 5:
		namaBulan = "Mei"
	case 6:
		namaBulan = "Juni"
	case 7:
		namaBulan = "Juli"
	case 8:
		namaBulan = "Agustus"
	case 9:
		namaBulan = "September"
	case 10:
		namaBulan = "Oktober"
	case 11:
		namaBulan = "November"
	case 12:
		namaBulan = "Desember"
	default:
		namaBulan = "Bulan tidak valid"
	}

	fmt.Printf("%d %s %d\n", tanggal, namaBulan, tahun)

	fmt.Println("=========================")

	fmt.Println("Soal 4")

	var tahunLahir = 2006
	if tahunLahir >= 1944 && tahunLahir <= 1964 {
		fmt.Println("Termasuk Generasi: Baby Boomer")
	} else if tahunLahir >= 1965 && tahunLahir <= 1979 {
		fmt.Println("Termasuk Generasi: Generasi X")
	} else if tahunLahir >= 1980 && tahunLahir <= 1994 {
		fmt.Println("Termasuk Generasi: Generasi Y (Millennials)")
	} else if tahunLahir >= 1995 && tahunLahir <= 2015 {
		fmt.Println("Termasuk Generasi: Generasi Z")
	} else {
		fmt.Println("Generasi tidak diketahui")
	}

	fmt.Println("=========================")

	fmt.Println("Soal 5")

	for i := 1; i <= 20; i++ {
		if i%2 != 0 && i%3 == 0 {
			fmt.Println(i, "- I Love Coding")
		} else if i%2 == 0 {
			fmt.Println(i, "- Berkualitas")
		} else {
			fmt.Println(i, "- Santai")
		}
	}
}
