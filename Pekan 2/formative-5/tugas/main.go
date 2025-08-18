package main

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// =========================
// soal 1
// =========================
func printKalimat(kalimat string, tahun int) {
	fmt.Printf("%s %d\n", kalimat, tahun)
}

// =========================
// soal 2
// =========================
func kelilingSegitigaSamaSisi(sisi int, detail bool) (string, error) {
	if sisi == 0 && detail {
		return "", errors.New("Maaf anda belum menginput sisi dari segitiga sama sisi")
	} else if sisi == 0 && !detail {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recover dari panic:", r)
			}
		}()
		panic("Maaf anda belum menginput sisi dari segitiga sama sisi")
	}
	keliling := sisi * 3
	if detail {
		return fmt.Sprintf("keliling segitiga sama sisinya dengan sisi %d cm adalah %d cm", sisi, keliling), nil
	}
	return fmt.Sprintf("%d", keliling), nil
}

// =========================
// soal 3
// =========================
func tambahAngka(nilai int, angka *int) {
	*angka += nilai
}

func cetakAngka(angka *int) {
	fmt.Println("Total angka:", *angka)
}

// =========================
// soal 4
// =========================
func tambahPhones(phones *[]string) {
	*phones = append(*phones,
		"Xiaomi",
		"Asus",
		"IPhone",
		"Samsung",
		"Oppo",
		"Realme",
		"Vivo",
	)
	sort.Strings(*phones)
	for i, p := range *phones {
		fmt.Printf("%d. %s\n", i+1, p)
		time.Sleep(1 * time.Second)
	}
}

// =========================
// soal 5
// =========================
func tampilkanPhonesDenganWG(wg *sync.WaitGroup, phones []string) {
	defer wg.Done()
	sort.Strings(phones)
	for i, p := range phones {
		fmt.Printf("%d. %s\n", i+1, p)
		time.Sleep(1 * time.Second)
	}
}

// =========================
// main program
// =========================
func main() {
	// soal 1
	defer printKalimat("Golang Backend Development", 2021)

	// soal 2
	fmt.Println("\n=== Soal 2 ===")
	if res, err := kelilingSegitigaSamaSisi(4, true); err == nil {
		fmt.Println(res)
	} else {
		fmt.Println("Error:", err)
	}

	if res, err := kelilingSegitigaSamaSisi(8, false); err == nil {
		fmt.Println(res)
	} else {
		fmt.Println("Error:", err)
	}

	if res, err := kelilingSegitigaSamaSisi(0, true); err == nil {
		fmt.Println(res)
	} else {
		fmt.Println("Error:", err)
	}

	if res, err := kelilingSegitigaSamaSisi(0, false); err == nil {
		fmt.Println(res)
	} else {
		fmt.Println("Error:", err)
	}

	// soal 3
	fmt.Println("\n=== Soal 3 ===")
	angka := 1
	defer cetakAngka(&angka)
	tambahAngka(7, &angka)
	tambahAngka(6, &angka)
	tambahAngka(-1, &angka)
	tambahAngka(9, &angka)

	// soal 4
	fmt.Println("\n=== Soal 4 ===")
	var phones []string
	tambahPhones(&phones)

	// soal 5
	fmt.Println("\n=== Soal 5 ===")
	var wg sync.WaitGroup
	phones2 := []string{"Xiaomi", "Asus", "Iphone", "Samsung", "Oppo", "Realme", "Vivo"}
	wg.Add(1)
	go tampilkanPhonesDenganWG(&wg, phones2)
	wg.Wait()
}
