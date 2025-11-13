package phase2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func mockGetExchRatesUSD(date string) map[string]float64 {
	return map[string]float64{
		"USD": 1.0, "EUR": 0.7459, "CAD": 1.0, "AUD": 0.995, "SRD": 2.702, "MNT": 1197,
	}
}

func mockBadGetExchRatesUSD(date string) map[string]float64 {
	return nil
}

func TestCalcExchangeOnDate(t *testing.T) {
	type testCase struct {
		// input params
		value float64
		base string
		conv string
		date string
		// expected values
		expected float64
		err error
	}

	t.Run("valid exchange rates", func(t *testing.T) {
		tests := []testCase{
			{value: 100.00, base:"USD", conv: "EUR", date:"2010=12=15", expected: 74.59},
			{value: 100.00, base:"CAD", conv: "AUD", date:"2010=12=15", expected: 99.5},
			{value: 100.00, base:"SRD", conv: "MNT", date:"2010=12=15", expected: 44300.52},

		}

		for _, test := range tests{
			actual, err := CalcExchOnDate(test.value, test.base, test.conv, test.date, mockGetExchRatesUSD)
			assert.NoError(t, err)
			assert.Equal(t, test.expected, actual)
		}
	})

	t.Run("invalid exchange rates", func(t *testing.T) {
		_, err := CalcExchOnDate(100, "AUD", "CAD", "2010-01-01", mockBadGetExchRatesUSD)
		assert.ErrorIs(t, err, conversionError)
	})
}