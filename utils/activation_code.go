package utils

import "fmt"

func GenerateInviteCode(agencyId int) string {

	return GetMD5Hash(fmt.Sprintf("%d-%f", agencyId, MicroTime()))
}

func GenerateInviteLink(websiteUrl, activationCode string) string {

	return fmt.Sprintf("%s/invite/%s", websiteUrl, activationCode)
}
