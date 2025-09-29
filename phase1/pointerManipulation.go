package phase1

func PointerManipulation (x *int) int {
	(*x)++
	return *x
}