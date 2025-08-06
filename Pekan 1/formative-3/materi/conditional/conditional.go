package conditional

import "fmt"

func RunConditionalFile() {
	// tetep pake key if else else if, sama kaya bahasa lain cuman bedanya untuk kondisi nya gaperlu pake tanda () tapi langsung
	// tulisin kondisi dan statement nya contoh:

	fmt.Println("Conditional Basic")
	if true {
		fmt.Println("Contoh if jika di jalankan")
	}

	// gaakan jalan sih karna false
	if false {
		fmt.Println("Tidak dijalankan")
	}

	fmt.Println("Branching / Percabangan")
	var mood = "sad"
	if mood == "happy" {
		fmt.Println("hari ini aku bahagia!")
	} else {
		fmt.Println("ga bahagia ah")
	}

	fmt.Println("\n Conditional Branching")
	var minimarketStatus = "close"
	var minuteRemainingToOpen = 5
	if minimarketStatus == "open" {
		fmt.Println("saya akan membeli telur dan buah")
	} else if minuteRemainingToOpen <= 5 {
		fmt.Println("minimarket buka sebentar lagi, saya tungguin")
	} else {
		fmt.Println("minimarket tutup, saya pulang lagi")
	}

	fmt.Println("\n Temporary If else")

	if minimarketStatus, minuteRemainingToOpen := "close", 5; minimarketStatus == "open" {
		fmt.Println("saya akan membeli telur dan buah")
	} else if minuteRemainingToOpen <= 5 {
		fmt.Println("minimarket buka sebentar lagi, saya tungguin")
	} else {
		fmt.Println("minimarket tutup, saya pulang lagi")
	}


	fmt.Println("\n keyword falltrough")

	var point = 6

	switch {
	case point == 8:
		fmt.Println("perfect")
	case (point < 8) && (point > 3):
		fmt.Println("awesome")
		fallthrough
	case point < 5:
		fmt.Println("you need to learn more")
	default:
		{
			fmt.Println("not bad")
			fmt.Println("you need to learn more")
		}
	}
}
