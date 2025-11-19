package utils

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	RegExpr_DateTime        = regexp.MustCompile(`[[][0-9]{2}/[0-9]{2}/[0-9]{4} [0-9]{2}:[0-9]{2}:[0-9]{2}[]]`)
	RegExpr_DateTimeAndName = regexp.MustCompile(`[[][0-9]{2}/[0-9]{2}/[0-9]{4} [0-9]{2}:[0-9]{2}:[0-9]{2}, [a-zA-Z\W]+[]]`)
)

func PrepareBookingNotes(notes string) string {

	return MultiReplace(notes, "\n", "<br />")
}

func GenerateBookingNote(noteTime time.Time, userName, message string) string {

	return fmt.Sprintf("[%s, %s] %s",
		noteTime.Format(LayoutDDMMYYYY_HH_MM_SS_Backslash),
		userName,
		message,
	)
}

func AppendBookingNote(currentNone string, newNotes []string) string {

	newNoteText := strings.Join(newNotes, "\n")

	if currentNone == "" {
		return newNoteText
	}

	return fmt.Sprintf("%s\n\n%s", currentNone, newNoteText)
}

func PrependBookingNote(currentNone string, newNotes []string) string {

	newNoteText := strings.Join(newNotes, "\n")

	if currentNone == "" {
		return newNoteText
	}

	return fmt.Sprintf("%s\n\n%s", newNoteText, currentNone)
}

func RemoveDatetime(str string) string {

	return RegExpr_DateTimeAndName.ReplaceAllString(RegExpr_DateTime.ReplaceAllString(str, ""), "")
}
