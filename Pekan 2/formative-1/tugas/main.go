package main

import "fmt"

// Soal 1
func introduce(sentence *string, name, gender, job, age string) {
	var title string
	if gender == "laki-laki" {
		title = "Pak"
	} else {
		title = "Bu"
	}
	*sentence = fmt.Sprintf("%s %s adalah seorang %s yang berusia %s tahun", title, name, job, age)
}

// Soal 2
func tambahBuah(buah *[]string) {
	*buah = append(*buah,
		"Jeruk",
		"Semangka",
		"Mangga",
		"Strawberry",
		"Durian",
		"Manggis",
		"Alpukat",
	)
}

// Soal 3
func tambahDataFilm(title, duration, genre, year string, dataFilm *[]map[string]string) {
	film := map[string]string{
		"title":    title,
		"duration": duration,
		"genre":    genre,
		"year":     year,
	}
	*dataFilm = append(*dataFilm, film)
}

// Soal 4
func ubahMenjadiGenap(arr *[5]int) {
	for i := range arr {
		arr[i] = arr[i] * 2
	}
}

func main() {
	// === Soal 1 ===
	var sentence string
	introduce(&sentence, "John", "laki-laki", "penulis", "30")
	fmt.Println(sentence) // Pak John adalah seorang penulis yang berusia 30 tahun
	introduce(&sentence, "Sarah", "perempuan", "model", "28")
	fmt.Println(sentence) // Bu Sarah adalah seorang model yang berusia 28 tahun

	fmt.Println()

	// === Soal 2 ===
	var buah = []string{}
	tambahBuah(&buah)
	for i, b := range buah {
		fmt.Printf("%d. %s\n", i+1, b)
	}

	fmt.Println()

	// === Soal 3 ===
	var dataFilm = []map[string]string{}
	tambahDataFilm("LOTR", "2 jam", "action", "1999", &dataFilm)
	tambahDataFilm("avenger", "2 jam", "action", "2019", &dataFilm)
	tambahDataFilm("spiderman", "2 jam", "action", "2004", &dataFilm)
	tambahDataFilm("juon", "2 jam", "horror", "2004", &dataFilm)

	for i, film := range dataFilm {
		fmt.Printf("%d. Title: %s\n", i+1, film["title"])
		fmt.Printf("   Duration: %s\n", film["duration"])
		fmt.Printf("   Genre: %s\n", film["genre"])
		fmt.Printf("   Year: %s\n", film["year"])
	}

	fmt.Println()

	// === Soal 4 ===
	arr := [5]int{1, 2, 3, 4, 5}
	fmt.Println("Sebelum:", arr)
	ubahMenjadiGenap(&arr)
	fmt.Println("Sesudah:", arr)
}
