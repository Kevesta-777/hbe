package utils

import (
	"time"
)

func MoreStrictDeadline(newDeadline, originalDeadline string) bool {

	originalDeadlineTime, originalDeadlineTimeErr := time.Parse(LayoutYYYYMMDD, originalDeadline)
	newDeadlineTime, newDeadlineTimeErr := time.Parse(LayoutYYYYMMDD, newDeadline)

	if originalDeadlineTimeErr == nil && newDeadlineTimeErr != nil {
		return true
	}

	if originalDeadlineTimeErr == nil && newDeadlineTimeErr == nil {

		return newDeadlineTime.Before(originalDeadlineTime)
	}

	return false
}

func CheckCancellationDeadlineFoHeld(requestedCancellationDeadline, returnedCancellationDeadline string) bool {

	passCancellationDeadlineCheck := requestedCancellationDeadline == returnedCancellationDeadline || requestedCancellationDeadline == ""

	if passCancellationDeadlineCheck {

		if requestedCancellationDeadline != "" {

			if returnedCancellationDeadline == "" {
				passCancellationDeadlineCheck = false
			} else {

				requestedCancellationDeadlineTime, _ := time.Parse(LayoutYYYYMMDD, requestedCancellationDeadline)
				returnedCancellationDeadlineTime, _ := time.Parse(LayoutYYYYMMDD, returnedCancellationDeadline)

				if returnedCancellationDeadlineTime.Before(requestedCancellationDeadlineTime) {

					if returnedCancellationDeadlineTime.Before(time.Now().AddDate(0, 0, 9)) {

						passCancellationDeadlineCheck = false
					} else {

						if requestedCancellationDeadlineTime.Sub(returnedCancellationDeadlineTime).Hours()/24.0 > 3 {
							passCancellationDeadlineCheck = false
						}
					}
				}
			}
		}
	}

	return passCancellationDeadlineCheck
}
