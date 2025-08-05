package main

import (
	"fmt"
	"strings"
	"strconv"
)

func main() {
	// Soal 1
	fmt.Println("Soal 1")
	var kata1 = "Bootcamp"
	var kata2 = "Digital"
	var kata3 = "Skill"
	var kata4 = "Sanbercode"
	var kata5 = "Golang"

	// Menggabungkan dan menampilkan kalimat
	kalimat := kata1 + " " + kata2 + " " + kata3 + " " + kata4 + " " + kata5
	fmt.Println(kalimat)

	fmt.Println("====================================")

	// soal 2
	fmt.Println("Soal 2")
	hello := "Halo Dunia"
	fmt.Println("Sebelum diganti:", hello)

	// Menggunakan strings.Replace untuk mengganti "Dunia" dengan "Golang"
	helloGolang := strings.Replace(hello, "Dunia", "Golang", -1)
	fmt.Println("Setelah diganti:", helloGolang)

	fmt.Println("====================================")

	// soal 3
	fmt.Println("Soal 3")
	var kataPertama = "saya"
	var kataKedua = "senang"
	var kataKetiga = "belajar"
	var kataKeempat = "golang"

	// Mengubah format sesuai dengan output yang diinginkan
	// saya tetap lowercase
	// Senang - huruf pertama uppercase
	kataKeduaFormatted := strings.ToUpper(string(kataKedua[0])) + kataKedua[1:]
	// belajaR - ambil semua huruf kecuali huruf terakhir :len(kataKetiga)-1 (slice expression) itu kaya ambil
	// belaja tanpa r, terus huruf terakhir nya toUpper biar jadi capitalize
	kataKetigaFormatted := kataKetiga[:len(kataKetiga)-1] + strings.ToUpper(string(kataKetiga[len(kataKetiga)-1]))
	// GOLANG - semua huruf uppercase
	kataKeempatFormatted := strings.ToUpper(kataKeempat)

	// Gabungkan semua kata
	kalimatFinal := kataPertama + " " + kataKeduaFormatted + " " + kataKetigaFormatted + " " + kataKeempatFormatted
	fmt.Println(kalimatFinal)

	fmt.Println("====================================")

	// soal 4
	fmt.Println("Soal 4")
	var angkaPertama= "8";
	var angkaKedua= "5";
	var angkaKetiga= "6";
	var angkaKeempat = "7";

	// Konversi string ke integer menggunakan strconv.Atoi()
	intPertama, _ := strconv.Atoi(angkaPertama)
	intKedua, _ := strconv.Atoi(angkaKedua)
	intKetiga, _ := strconv.Atoi(angkaKetiga)
	intKeempat, _ := strconv.Atoi(angkaKeempat)
	
	// Tampilkan hasil konversi
	fmt.Println("Angka pertama (int):", intPertama)
	fmt.Println("Angka kedua (int):", intKedua)
	fmt.Println("Angka ketiga (int):", intKetiga)
	fmt.Println("Angka keempat (int):", intKeempat)
	
	// Jumlahkan semua angka
	total := intPertama + intKedua + intKetiga + intKeempat
	fmt.Println("Total penjumlahan:", total)

	fmt.Println("====================================")

	// soal 5
	fmt.Println("Soal 5")
	var panjangPersegiPanjang string = "8"
	var lebarPersegiPanjang string = "5"
	var alasSegitiga string = "6"
	var tinggiSegitiga string = "7"

	// Konversi string ke integer
	panjang, _ := strconv.Atoi(panjangPersegiPanjang)
	lebar, _ := strconv.Atoi(lebarPersegiPanjang)
	alas, _ := strconv.Atoi(alasSegitiga)
	tinggi, _ := strconv.Atoi(tinggiSegitiga)

	// Variabel hasil perhitungan
	var luasPersegiPanjang int
	var kelilingPersegiPanjang int
	var luasSegitiga int

	// Hitung luas dan keliling
	luasPersegiPanjang = panjang * lebar
	kelilingPersegiPanjang = 2 * (panjang + lebar)
	luasSegitiga = (alas * tinggi) / 2

	// Tampilkan hasil
	fmt.Println("Luas Persegi Panjang:", luasPersegiPanjang)
	fmt.Println("Keliling Persegi Panjang:", kelilingPersegiPanjang)
	fmt.Println("Luas Segitiga:", luasSegitiga)
}
