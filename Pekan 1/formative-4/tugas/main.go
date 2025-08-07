package main

import "fmt"

func main() {
	// Soal 5 dihari kemarin
	title("Soal 5 kemarin")
	for i := 1; i <= 20; i++ {
		if i%2 != 0 && i%3 == 0 {
			fmt.Println(i, "- I Love Coding")
		} else if i%2 == 0 {
			fmt.Println(i, "- Berkualitas")
		} else {
			fmt.Println(i, "- Santai")
		}
	}

	divider()
	title("Soal 1")
	for i := 1; i <= 7; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("#")
		}
		fmt.Println()
	}

	divider()
	title("Soal 2")
	var kalimat = [...]string{"aku", "dan", "saya", "sangat", "senang", "belajar", "golang"}
	slicingValue := kalimat[2:]

	fmt.Println("Hasil \t:", slicingValue)

	divider()
	title("Soal 3")
	var sayuran = []string{}

	sayuran = append(sayuran, "Bayam", "Buncis", "Kangkung", "Kubis", "Seledri", "Tauge", "Timun")

	for i, nama := range sayuran {
		fmt.Printf("%d. %s\n", i+1, nama)
	}

	divider()
	title("Soal 4")
	var satuan = map[string]int{
		"panjang": 7,
		"lebar":   4,
		"tinggi":  6,
	}

	for key, value := range satuan {
		fmt.Printf("%s = %d\n", key, value)
	}

	volume := satuan["panjang"] * satuan["lebar"] * satuan["tinggi"]
	fmt.Printf("Volume balok = %d\n", volume)
}

func divider() {
	fmt.Println("======================")
}

func title(value string) {
	fmt.Println(value)
}
