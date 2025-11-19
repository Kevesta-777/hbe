package utils

func PriceToInt(value float32) int {
	return int(value * 100.0)
}

func PriceToFloat(value int) float32 {
	return float32(value/100) + float32(value%100)*0.01
}
