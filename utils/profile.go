package utils

//MARKET SPECIFIC LOGIC
func GetProfileCode(profileId int) string {

	if profileId == 1 {
		return "AU"
	} else if profileId == 2 {
		return "US"
	} else if profileId == 3 {
		return "NZ"
	} else if profileId == 4 {
		return "IN"
	}

	return ""
}

func GeneratePhoneNumberFromCountryCode(profileId int) string {

	phone := " +612 8294 9690"

	if profileId == 2 {
		phone = "+1 888 788 9644"
	}
	if profileId == 3 {
		phone = "+612 8294 9690"
	}
	if profileId == 4 {
		phone = " 91 8294 9690"
	}
	return phone
}
