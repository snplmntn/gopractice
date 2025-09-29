package main

import (
	"fmt"
	"github.com/snplmntn/gopractice/phase1"
)

func main() {
	callPointerManipulation()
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