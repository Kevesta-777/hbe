package utils

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

func HtmlFormatter(str string) template.HTML {
	return template.HTML(str)
}

func DateDDMMMYYYFormat(args ...interface{}) string {

	if len(args) == 1 {

		var value time.Time
		var ok bool

		value, ok = args[0].(time.Time)

		if ok {
			return value.Format(LayoutDD_Month_YYYY)
		}
	}

	return ""
}

func DateDDMMMYYYHHMMFormat(args ...interface{}) string {

	if len(args) == 1 {

		var ok bool

		value, ok := args[0].(time.Time)

		if ok {
			if value.Year() < 1900 {
				return ""
			}
			return value.Format(LayoutDD_Month_YYYY_HH_MM)
		}
	}

	return ""
}

func DateDDMMMYYYAtHHMMFormat(args ...interface{}) string {

	if len(args) == 1 {

		var ok bool

		value, ok := args[0].(string)

		if ok {
			timeVal, _ := time.Parse("2006-01-02T15:04:05", value)
			return timeVal.Format(LayoutDD_Month_YYYY_AT_HH_MM)
		}
	}

	return ""
}

func AddInt(args ...interface{}) int {

	if len(args) == 2 {

		var value1 int
		var value2 int
		var ok bool

		value1, ok = args[0].(int)

		if ok {

			value2, ok = args[1].(int)

			return value1 + value2
		}
	}

	return 0
}

func CurrencyFormatter(args ...interface{}) string {

	if len(args) == 1 {

		var value float32
		var ok bool

		value, ok = args[0].(float32)

		if ok {

			return fmt.Sprintf("$%.2f", value)
		}
	}

	return ""
}

func CurrencyFormatterCustomCurrency(args ...interface{}) string {

	if len(args) == 2 {

		var value float32
		var currency string
		var ok, okCurrency bool

		value, ok = args[0].(float32)
		currency, okCurrency = args[1].(string)

		if ok && okCurrency {

			return fmt.Sprintf("%s %.2f", currency, value)
		}
	}

	return ""
}

func WholeNumberFormatter(args ...interface{}) string {

	if len(args) == 1 {

		var value float32
		var ok bool

		value, ok = args[0].(float32)

		if ok {

			return fmt.Sprintf("%.0f", value)
		}
	}

	return ""
}

func PluralFormatter(args ...interface{}) string {

	if len(args) == 2 {

		var name string
		var value int
		var ok bool

		value, ok = args[1].(int)

		if ok {

			name, ok = args[0].(string)

			if ok {

				return Plural(name, value)
			}
		}
	}

	return ""
}

func Plural(word string, num int) string {
	ending := ""
	if num != 1 {
		ending = "s"

		if strings.ToLower(word) == "child" {
			word = "children"
			ending = ""
		}
	}

	return fmt.Sprintf("%s%s", word, ending)
}

func ConditionalOperator(args ...interface{}) string {

	if len(args) == 3 {

		var (
			condition bool
			value1    string
			value2    string
			ok        bool
		)

		condition, ok = args[0].(bool)
		if ok {
			value1, ok = args[1].(string)
			if ok {
				value2, ok = args[2].(string)
			}
		}

		if ok {

			if condition {
				return value1
			} else {
				return value2
			}
		}
	}

	return ""
}
