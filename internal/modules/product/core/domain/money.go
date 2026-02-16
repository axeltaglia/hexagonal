package domain

import "strconv"

type Money int64

func (m *Money) ToString() string {
	return "$" + strconv.FormatInt(int64(*m), 10)
}

func NewMoney(money int64) (Money, error) {
	if money < 0 {
		return Money(0), ErrMoneyNegative
	}
	return Money(money), nil
}
