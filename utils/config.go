package utils

import (
	"fmt"
	"os"
	"strings"

	. "github.com/ahmetb/go-linq"
)

func ReadEmailsFromConfig(emailStr string) []string {

	emails := strings.Split(emailStr, ",")

	From(emails).Where(func(arg1 interface{}) bool {
		return strings.Trim(arg1.(string), " ") != ""
	}).ToSlice(&emails)

	return emails
}

func GetAdminEmails(profileId int) []string {

	return ReadEmailsFromConfig(os.Getenv(GetAdminEmailTag(profileId)))
}

func GetSupportEmails(profileId int) []string {

	return ReadEmailsFromConfig(os.Getenv(GetSupportEmailTag(profileId)))
}

func GetSupportBEmails(profileId int) []string {

	return ReadEmailsFromConfig(os.Getenv(GetSupportBEmailTag(profileId)))
}

func GetSupportEmailTag(profileId int) string {
	return fmt.Sprintf("ROOMRES_%s_SUPPORT_EMAIL_LIST", GetProfileCode(profileId))
}

func GetSupportBEmailTag(profileId int) string {
	return fmt.Sprintf("ROOMRES_%s_SUPPORT_B_EMAIL_LIST", GetProfileCode(profileId))
}

func GetAdminEmailTag(profileId int) string {
	return fmt.Sprintf("ROOMRES_%s_ADMIN_EMAIL_LIST", GetProfileCode(profileId))
}

func ConvertToEmailAddresses(emails []string) []*EmailAddress {

	emailsAddr := []*EmailAddress{}

	for _, email := range emails {
		emailsAddr = append(emailsAddr, &EmailAddress{Email: email})
	}

	return emailsAddr
}
