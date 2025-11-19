package utils

func CheckFlag(value, flag int) bool {
	return (value & flag) == flag
}
