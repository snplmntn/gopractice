package phase1

func GetSum (number[] int) int {
	var sum int
	for i := range number {
		sum+=number[i]
	}

	return sum
}

func GetEvenSum(number[] int) int {
	var sum int
	for i := range number {
		if number[i] % 2 == 0 {
			sum+=number[i]
		}
	}

	return sum
}

func GetOddSum(number[] int) int {
	var sum int
	for i := range number {
		if number[i] % 2 != 0 {
			sum+=number[i]
		}
	}

	return sum
}