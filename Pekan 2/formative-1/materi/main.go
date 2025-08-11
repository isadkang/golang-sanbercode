package main

import "fmt"

func main() {
	// 1. Dasar pointer: referencing & dereferencing
	var numberA int = 4
	var numberB *int = &numberA // referencing (&)

	fmt.Println("=== 1. Dasar Pointer ===")
	fmt.Println("numberA (value)   :", numberA)   // 4
	fmt.Println("numberA (address) :", &numberA) // alamat memori numberA
	fmt.Println("numberB (value)   :", *numberB) // dereferencing (*)
	fmt.Println("numberB (address) :", numberB)  // alamat memori yang sama dengan numberA

	// 2. Efek perubahan nilai
	fmt.Println("\n=== 2. Efek Perubahan Nilai ===")
	numberA = 5
	fmt.Println("Setelah numberA diubah menjadi 5:")
	fmt.Println("numberA (value)   :", numberA)
	fmt.Println("numberB (value)   :", *numberB) // ikut berubah

	// 3. Parameter pointer
	fmt.Println("\n=== 3. Parameter Pointer ===")
	var number = 4
	fmt.Println("before :", number)
	change(&number, 10)
	fmt.Println("after  :", number) // berubah karena lewat pointer

	// 🔍 4. Eksperimen: pointer ke pointer
	fmt.Println("\n=== 🔍 Eksperimen: Pointer ke Pointer ===")
	var ptr1 *int = &number
	var ptr2 **int = &ptr1 // pointer ke pointer
	fmt.Println("ptr1 (value)       :", *ptr1)  // ambil nilai number
	fmt.Println("ptr2 (value)       :", **ptr2) // ambil nilai number lewat dua dereference
	fmt.Println("ptr1 (address)     :", ptr1)
	fmt.Println("ptr2 (address)     :", ptr2)

	// 🔍 5. Eksperimen: pointer pada slice (efeknya beda)
	fmt.Println("\n=== 🔍 Eksperimen: Pointer pada Slice ===")
	sliceA := []int{1, 2, 3}
	sliceB := sliceA // sebenarnya copy referensi internal slice
	sliceB[0] = 99
	fmt.Println("sliceA :", sliceA) // ikut berubah
	fmt.Println("sliceB :", sliceB)

	// 🔍 6. Eksperimen: pointer nil
	fmt.Println("\n=== 🔍 Eksperimen: Pointer nil ===")
	var nilPtr *int
	fmt.Println("nilPtr value  :", nilPtr)
	if nilPtr == nil {
		fmt.Println("nilPtr is nil, tidak menunjuk ke alamat apapun")
	}

	// 🔍 7. Eksperimen: ubah nilai lewat pointer tanpa variabel awal
	fmt.Println("\n=== 🔍 Eksperimen: Pointer dari new() ===")
	ptrNew := new(int) // buat pointer langsung
	fmt.Println("Sebelum diubah :", *ptrNew)
	*ptrNew = 42
	fmt.Println("Setelah diubah :", *ptrNew)
}

// fungsi untuk mengubah nilai lewat pointer
func change(original *int, value int) {
	*original = value
}