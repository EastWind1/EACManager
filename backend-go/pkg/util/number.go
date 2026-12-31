package util

import "math"

// RoundMoney 金额统一保留两位小数。
func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}
