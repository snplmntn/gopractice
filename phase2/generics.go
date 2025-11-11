package phase2

func Calculate[T int | float32](slice *[]T) T{
	var sum T 
	for _, v := range *slice {
		sum+=v
	}
	return sum
}