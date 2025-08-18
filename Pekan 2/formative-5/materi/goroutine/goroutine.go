package main

import (
	"fmt"
	"sync"
	"time"
)

// ========= Eksperimen 1: Goroutine dasar =========
func say(text string) {
	for i := 0; i < 3; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(text, i)
	}
}

// ========= Eksperimen 2: Channel Unbuffered =========
func kirimData(ch chan string) {
	ch <- "Data dari goroutine!"
}

// ========= Eksperimen 3: Channel Buffered =========
func bufferedChannel(ch chan int) {
	for i := 1; i <= 3; i++ {
		ch <- i * 10
	}
	close(ch)
}

// ========= Eksperimen 4: WaitGroup =========
func printWithWG(text string, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 3; i++ {
		fmt.Println(text, i)
	}
}

func main() {
	// ========== 1. Goroutine dasar ==========
	fmt.Println("\n=== Eksperimen 1: Goroutine dasar ===")
	go say("world")
	say("hello")

	// ========== 2. Channel Unbuffered ==========
	fmt.Println("\n=== Eksperimen 2: Channel Unbuffered ===")
	ch := make(chan string)
	go kirimData(ch)
	fmt.Println(<-ch)

	// ========== 3. Channel Buffered ==========
	fmt.Println("\n=== Eksperimen 3: Channel Buffered ===")
	chBuf := make(chan int, 3)
	go bufferedChannel(chBuf)
	for val := range chBuf {
		fmt.Println("Menerima:", val)
	}

	// ========== 4. WaitGroup ==========
	fmt.Println("\n=== Eksperimen 4: WaitGroup ===")
	var wg sync.WaitGroup
	wg.Add(2)
	go printWithWG("Halo", &wg)
	go printWithWG("Dunia", &wg)
	wg.Wait()
}
