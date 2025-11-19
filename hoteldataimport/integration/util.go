package integration

import (
	"fmt"
	"strconv"
)

func ConvertFloat64ToString(s float64) string {
	return fmt.Sprintf("%f", s)
}
func ConvertFloat32ToString(s float32) string {
	return fmt.Sprintf("%f", s)
}
func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}

func ConvertStringToFloat32(s string) float32 {
	value, err := strconv.ParseFloat(s, 32)
	if err != nil {
		// do something sensible
	}
	return float32(value)
}

func ConvertStringToFloat64(s string) float64 {
	value, err := strconv.ParseFloat(s, 64)
	if err != nil {
		// do something sensible
	}
	return value
}

func ConvertStringToInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		// do something sensible
	}
	return i
}
