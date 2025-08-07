package main

import "fmt"

func main() {
	// Default array
	var names [4]string
	names[0] = "Sanber"
	names[1] = "Code"
	names[2] = "Golang"
	names[3] = "BATCH 69"

	fmt.Println("====================")

	fmt.Println(names)
	fmt.Println(names[0], names[1], names[2], names[3])

	fmt.Println("====================")

	// Inisialisasi nilai awal
	var animals = [2]string{"Cat", "Duck"}
	fmt.Println(animals)

	fmt.Println("====================")

	// Inisialisasi nilai awal tanpa jumlah elemen
	var numbers = [...]int{1, 2, 3, 4, 5, 6}
	fmt.Println("Data array \t:", numbers)
	// len: panjang index atau elemen
	fmt.Println("panjang elemen \t:", len(numbers))

	// Array multi dimensi
	fmt.Println("====================")

	var numbers1 = [2][3]int{[3]int{3, 2, 3}, [3]int{3, 4, 5}}
	var numbers2 = [2][3]int{{3, 2, 3}, {3, 4, 5}}

	fmt.Println("numbers1", numbers1)
	fmt.Println("numbers2", numbers2)

	fmt.Println("====================")
	// Array slice
	// perbedaaan slice dan array itu diketahui disaat jika jumlah elemen tidak di deklarasikan berati slice, sebaliknya array
	var fruits = []string{"Apple", "Banana", "Pinapple", "Watermelon"}
	var newFruits = fruits[1:3]

	fmt.Println(newFruits)

	fmt.Println("====================")

	// Cap
	fmt.Println(len(fruits)) // len: 4
	fmt.Println(cap(fruits)) // cap: 4

	var aFruits = fruits[0:3]
	fmt.Println(len(aFruits)) // len: 3
	fmt.Println(cap(aFruits)) // cap: 4

	var bFruits = fruits[1:4]
	fmt.Println(len(bFruits)) // len: 3
	fmt.Println(cap(bFruits)) // cap: 3

	fmt.Println("====================")
	// Append
	var cFruits = append(fruits, "Mango")
	fmt.Println("Parent \t:", fruits)
	fmt.Println("Child \t:", cFruits)

	fmt.Println("====================")
	// Copy
	dst := make([]string, 3)
	fmt.Printf("%T\n", dst)
	src := []string{"watermelon", "pinnaple", "apple", "orange"}
	n := copy(dst, src)

	fmt.Println(dst) // watermelon pinnaple apple
	fmt.Println(src) // watermelon pinnaple apple orange
	fmt.Println(n)   // 3
}
