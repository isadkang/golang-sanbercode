// ==================== Ringkasan Materi Hari 10 ====================
//
// 1. Defer
//    - Menunda eksekusi fungsi sampai fungsi induk selesai.
//    - Tetap jalan meskipun ada error/panic.
//    - Biasanya ditulis di awal fungsi.
//
// 2. Panic
//    - Menghentikan program secara paksa.
//    - Tetap mengeksekusi defer sebelum berhenti.
//
// 3. Recover
//    - Menangkap panic supaya program tidak berhenti total.
//    - Harus dipanggil di dalam fungsi yang di-defer.
//
// 4. Error
//    - Tipe bawaan Go untuk representasi kesalahan.
//    - Banyak fungsi Go yang mengembalikan (hasil, error).
//    - Bisa bikin custom error pakai errors.New().
//
// 5. Package Umum:
//    - os   : akses argumen CLI, hostname, dll.
//    - math : fungsi matematika (Round, Floor, Ceil, Max, Min).
//    - time : manajemen waktu (Now, Date, Parse, Sleep).
//    - sort : mengurutkan slice.

package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"time"
)

// fungsi untuk logging, dicoba dengan defer
func logging() {
	fmt.Println("Selesai menjalankan fungsi (via defer)")
}

// fungsi dengan panic & recover
func runApp(error bool) {
	defer func() {
		if msg := recover(); msg != nil {
			fmt.Println("Recover: Ada panic,", msg)
		}
	}()
	defer logging()

	if error {
		panic("Aplikasi error, terhenti sementara")
	}

	fmt.Println("Aplikasi berjalan normal")
}

// fungsi pembagian dengan custom error
func pembagian(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("Pembagi tidak boleh NOL")
	}
	return float64(a) / float64(b), nil
}

func main() {
	// ==================== Soal 1: Defer ====================
	fmt.Println("\n=== Soal 1: Defer ===")
	func() {
		defer logging()
		fmt.Println("Fungsi utama berjalan...")
	}()

	// ==================== Soal 2: Panic & Recover ====================
	fmt.Println("\n=== Soal 2: Panic & Recover ===")
	runApp(true)
	runApp(false)

	// ==================== Soal 3: Error & Custom Error ====================
	fmt.Println("\n=== Soal 3: Error & Custom Error ===")
	input := "123x"
	num, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Konversi gagal:", err.Error())
	} else {
		fmt.Println("Hasil konversi:", num)
	}

	hasil, err2 := pembagian(10, 0)
	if err2 != nil {
		fmt.Println("Error pembagian:", err2.Error())
	} else {
		fmt.Println("Hasil pembagian:", hasil)
	}

	// ==================== Soal 4: Package os ====================
	fmt.Println("\n=== Soal 4: Package os ===")
	fmt.Println("Argumen CLI:", os.Args)
	host, err3 := os.Hostname()
	if err3 == nil {
		fmt.Println("Hostname:", host)
	}

	// ==================== Soal 5: Package math ====================
	fmt.Println("\n=== Soal 5: Package math ===")
	fmt.Println("Round(1.7):", math.Round(1.7))
	fmt.Println("Floor(1.7):", math.Floor(1.7))
	fmt.Println("Ceil(1.3):", math.Ceil(1.3))
	fmt.Println("Max(10, 20):", math.Max(10, 20))
	fmt.Println("Min(10, 20):", math.Min(10, 20))

	// ==================== Soal 6: Package time ====================
	fmt.Println("\n=== Soal 6: Package time ===")
	now := time.Now()
	fmt.Println("Sekarang:", now)
	layout := "2006-01-02"
	tanggal, _ := time.Parse(layout, "1995-08-17")
	fmt.Println("Tanggal parsed:", tanggal)
	fmt.Println("Sleep 2 detik...")
	time.Sleep(2 * time.Second)
	fmt.Println("Lanjut setelah sleep")

	// ==================== Soal 7: Package sort ====================
	fmt.Println("\n=== Soal 7: Package sort ===")
	names := []string{"Go", "Bravo", "Gopher", "Alpha", "Grin", "Delta"}
	sort.Strings(names)
	fmt.Println("Sorted:", names)

	numbers := []int{42, 13, 7, 99, 5, 18}
	sort.Ints(numbers)
	fmt.Println("Sorted Angka:", numbers)
}