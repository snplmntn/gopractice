package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"github.com/snplmntn/gopractice/phase1"
	"github.com/snplmntn/gopractice/phase2"
)


func main() {
	callGenerics()
}

func init() {
    // Load .env file
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found or error loading it:", err)
        // Not fatal—program can continue with env vars set elsewhere
    }
}


func callGenerics() {
	var integers = []int{1, 2, 3}
	var floaters = []float32{2.1, 1.3, 3.5}

	fmt.Printf("\nResult for integers: %v", phase2.Calculate(&integers))
	fmt.Printf("\nResult for floaters: %v", phase2.Calculate(&floaters))

}

func callChannel() {
	var chickenChannel = make(chan string)
	var tofuChannel = make(chan string)
	var websites = []string{"shopee.ph", "lazada.com", "datablitz.com", "laundrykingmnl.com"}
	var MAX_CHICKEN_PRICE float32 = 140
	var MAX_TOFU_PRICE float32 = 10

	for i:=range websites {
		go phase2.CheckChickenPrice(&websites[i], &chickenChannel, &MAX_CHICKEN_PRICE)
		go phase2.CheckTofuPrice(&websites[i], &tofuChannel, &MAX_TOFU_PRICE)
	}
	phase2.SendMessage(&chickenChannel, &tofuChannel)
}
	

func callGoRoutine() {
	var rw = sync.RWMutex{}
	var wg = sync.WaitGroup{}
	var dbData = []string{"id1", "id2", "id3", "id4", "id5"}
	var results = []string{}

	t0 := time.Now()
	for i:=range dbData {
		wg.Add(1)
		go phase2.DbCall(i, dbData, &wg, &rw, &results)
	}
	wg.Wait()
	fmt.Printf("\n\nTotal execution time: %v", time.Since(t0))
	fmt.Printf("\nResults: %v", results)
}

func callPointerManipulation () {
	i := 20
	var num *int = &i
	fmt.Println(phase1.PointerManipulation(num))
}

func callStructAndMethod() {
	r := phase1.Rectangle{10, 0}
	phase1.PrintArea(r)
}

func callCustomErrorHandling () {
	result, err := phase1.Divide(12, 2)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result)
	}
}

func callWordFrequenceyCounter() {
	words := []string{"go", "js", "go", "ts", "go"}
	fmt.Println(phase1.WordFrequencyCounter(words)) // map[go:3 js:1 ts:1]
}

func callSumOfNumbers() {
	numbers := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(phase1.GetSum(numbers))
	fmt.Println(phase1.GetEvenSum(numbers))
	fmt.Println(phase1.GetOddSum(numbers))
}

func callTemperatureConverter() {
	var input float64 = 86
	fmt.Println(phase1.CelsiusToFahrenheit(input))
	fmt.Println(phase1.FahrenheitToCelsius(input))
}