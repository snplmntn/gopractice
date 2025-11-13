package phase2

import (
	"errors"
	"math"
)

var conversionError = errors.New("Error calculating exchange rate.")

type GetRatesFunc func(date string) map[string]float64

func CalcExchOnDate(value float64, base string, conv string, date string, getter GetRatesFunc) (float64, error) {
	var rates map[string]float64 = getter(date)
	if rates == nil {
		return -1, conversionError
	}

	baseRate, ok1 := rates[base] // Base Currency
	convRate, ok2 := rates[conv] // Conversion Currency
	
	if(!ok1 || !ok2) {
		return -1, conversionError
	}

	net := value*(convRate/baseRate)

	return math.Round(net*100)/100, nil

}