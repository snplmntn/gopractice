package phase1

import (
	"errors"
	"fmt"
	"math"
)

type Rectangle struct {
	Width float64
	Height float64
}

type Circle struct {
	Radius float64
}

func (a Rectangle) Area() (float64, error) {
	var err error

	if a.Width == 0 || a.Height == 0 {
		err = errors.New("width or height cannot be 0 to get the area")
		return 0, err
	}

	return a.Width * a.Height, err
}

func (a Circle) Area() (float64, error) {
	var err error

	if a.Radius == 0 {
		err = errors.New("radius cannot be 0 to get area")
		return 0, err
	}

	return math.Pi * math.Pow(a.Radius, 2), err
}

type shape interface {
	Area() (float64, error)
}

func PrintArea(a shape) {
	area, err := a.Area()

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(area)
	}

}