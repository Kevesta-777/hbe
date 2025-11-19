package utils

import "fmt"

const MaxStatementDescriptionLength int = 22

func RemoveSpecialCharacters(statementText string) string {

	return MultiReplaceAll(statementText, []string{"'", "`", "\""}, []string{"", "", ""})
}

func PrepareStatementText(statementText, defaultValue string) string {

	s := RemoveSpecialCharacters(statementText)

	if s == "" {
		return defaultValue
	}

	return s
}

func StripeAmountToSystemAmount(amount int64) float32 {
	return float32(amount) / 100.00
}

func GenerateStatementDescriptionAndSuffix(first, second, ref string) (string, string) {

	ref = MultiReplace(ref, "'", "")

	desc := fmt.Sprintf("%s %s %s", first, second, ref)

	firstPart := fmt.Sprintf("%s ", first)

	if len(desc) <= MaxStatementDescriptionLength {
		return firstPart, fmt.Sprintf("%s %s", second, ref)
	}

	desc = fmt.Sprintf("%s %s", first, ref)

	if len(desc) <= MaxStatementDescriptionLength {
		return firstPart, ref
	}

	return firstPart, ref[:MaxStatementDescriptionLength-len(firstPart)]
}

func GenerateStatementDescription(first, second, ref string) string {

	desc := fmt.Sprintf("%s %s %s", first, second, ref)

	if len(desc) <= MaxStatementDescriptionLength {
		return desc
	}

	desc = fmt.Sprintf("%s %s", first, ref)

	if len(desc) <= MaxStatementDescriptionLength {
		return desc
	}

	desc = fmt.Sprintf("%s ", first)
	desc = fmt.Sprintf("%s%s", desc, ref[:MaxStatementDescriptionLength-len(desc)])

	//desc = desc[len(desc)-MaxStatementDescriptionLength:]

	return desc
}
