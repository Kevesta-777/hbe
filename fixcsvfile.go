package main

import (
	"bytes"
	"csvreader"
	"csvwriter"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	fileName := os.Args[1]
	fieldNames := strings.Split(os.Args[2], "|")
	outputFileName := os.Args[3]

	FixCsvFile(fileName, fieldNames, outputFileName)
}

// ”

//go run fixcsvfile.go /Users/dmitrymarenkin/golibs/src/roomres/ActivePropertyList.txt "Name|Address1|Address2|City|StateProvince|Country|Location" /Users/dmitrymarenkin/golibs/src/roomres/ActivePropertyList-fixed.txt

func FixCsvFile(fileName string, fieldNames []string, outputFileName string) {

	var reader = csvreader.NewCsvFileReaderSep(0, fileName, "|")
	var writer, err = csvwriter.NewCsvFileWriterSep(outputFileName, "|")

	if err != nil {
		log.Fatal(err)
	}

	writer.WriteHeaders(reader.GetHeaders())

	line := map[string]string{}

	var counter int = 0

	for reader.Read() {

		for _, headerName := range reader.GetHeaders() {

			var value string = reader.GetCurrent(headerName)

			for _, fieldName := range fieldNames {

				if strings.EqualFold(headerName, fieldName) {

					value = "\"" + value + "\""

					break
				}
			}

			value = strings.Replace(strings.Replace(value, "”", "\"", -1), "“", "\"", -1)

			var quotesCounter = strings.Count(value, "\"")

			if quotesCounter > 0 {

				if quotesCounter == 1 {
					value = strings.Replace(value, "\"", "", -1)

				} else if quotesCounter%2 != 0 {
					value = strings.Replace(value, "\"", "", -1)

					fmt.Printf("Invalid number of quotes found %d %s", quotesCounter, value)
				}
			}

			value = fixQuotes(value)

			line[headerName] = value
		}

		writer.WriteItems(line)

		counter++
		if counter%10000 == 0 {
			fmt.Printf("%d\n", counter)
		}
	}

	writer.Close()
	reader.Close()
}

func fixQuotes(value string) string {

	var buffer bytes.Buffer

	var openQuote bool = false

	for i := 0; i < len(value); i++ {

		var sym string = value[i : i+1]

		if sym == "\"" {

			if openQuote {

				buffer.WriteString("”")
				openQuote = false
			} else {
				buffer.WriteString("“")
				openQuote = true
			}
		} else {
			buffer.WriteString(sym)
		}
	}

	return buffer.String()
}
