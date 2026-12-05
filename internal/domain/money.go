package domain

import "fmt"

const CurrencyETB = "ETB"

// Money is an amount in the SMALLEST unit (santim). 10050 means 100.50 ETB.
// A whole number (int64) is used, never a decimal, so there are no rounding errors.
type Money int64

// NewMoney makes a Money from santim. It must be greater than 0.
func NewMoney(minor int64) (Money, error) {
	if minor <= 0 {
		return 0, ErrInvalidAmount
	}
	return Money(minor), nil
}

// Minor returns the plain whole number of santim.
func (m Money) Minor() int64 { return int64(m) }

// String shows the amount for humans, for example "100.50".
func (m Money) String() string {
	sign := ""
	v := int64(m)
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}
