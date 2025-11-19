package utils

func LoyaltyStatus(num int) string {

	result := "Silver"
	if num == 2 {
		result = "Gold"
	}
	if num == 3 {
		result = "Platinum"
	}
	return result
}
