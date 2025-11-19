package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main1() {
	flag.Parse()
	var data []byte
	var err error
	switch flag.NArg() {
	case 0:

		_ = bufio.NewReader(os.Stdin)

		data, err = ioutil.ReadAll(os.Stdin)
		check(err)
		fmt.Printf("stdin data: %v\n", string(data))
		break
	case 1:
		data, err = ioutil.ReadFile(flag.Arg(0))
		check(err)
		fmt.Printf("file data: %v\n", string(data))
		break
	default:
		fmt.Printf("input must be from stdin or file\n")
		os.Exit(1)
	}
}

func main() {

	var reader *bufio.Reader
	var writer *bufio.Writer

	var fileName1 *string = flag.String("i", "", "File Name with Terms & Conditions to convert")
	var fileName2 *string = flag.String("o", "", "Output file")

	flag.Parse()

	if flag.NFlag() == 0 {
		reader = bufio.NewReader(os.Stdin)
		writer = bufio.NewWriter(os.Stdout)

	} else {

		{
			file, err := os.Open(*fileName1)
			if err != nil {
				panic(err)
			}

			reader = bufio.NewReader(file)
		}
		{
			file, err := os.Create(*fileName2)
			if err != nil {
				panic(err)
			}

			writer = bufio.NewWriter(file)
		}

	}

	defer writer.Flush()

	ConvertFile(reader, writer)
}

type TcConvertionContext struct {
	Start bool
}

func ConvertFile(reader *bufio.Reader, writer *bufio.Writer) {

	tc := &Tc{}
	context := &TcConvertionContext{Start: true}

	for {
		if line, err := reader.ReadString('\n'); err == nil {

			writer.WriteString(fmt.Sprintf("%s \n", line))
			AnalyseLine(line, tc, context)

		} else {

			break
		}
	}

	data, err := json.MarshalIndent(tc, "", "\t")

	if err != nil {
		panic(err)
	}

	writer.Write(data)

}

func AnalyseLine(line string, tc *Tc, context *TcConvertionContext) {

	line = strings.Trim(line, "\n ")

	if line == "" {
		return
	}

	if context.Start {

		tcSection := &TcSection{Title: line}
		tc.Sections = append(tc.Sections, tcSection)

		context.Start = false
		return
	}

	if line == strings.ToUpper(line) {
		tcSection := &TcSection{Title: line}
		tc.Sections = append(tc.Sections, tcSection)
		return
	}

	tcSection := tc.Sections[len(tc.Sections)-1]

	tcSectionItem := &TcSectionItem{Type: 1}

	words := strings.Split(strings.Trim(line, " "), " ")

	if len(words) > 0 && strings.Contains(words[0], ".") {

		_, err := strconv.Atoi(strings.Trim(words[0], "."))

		if err == nil {

			tcSectionItem.Msg = strings.Join(words[1:len(words)], " ")
			tcSectionItem.Type = 2
		}
	} else if len(words) > 0 && strings.Contains(words[0], "###") { //"•"

		tcSectionItem.Msg = strings.Join(words[1:len(words)], " ")
		tcSectionItem.Type = 3
	}

	if tcSectionItem.Type == 1 {
		tcSectionItem.Msg = line
		tcSection.Items = append(tcSection.Items, tcSectionItem)
	} else {

		if len(tcSection.Items) == 0 || tcSection.Items[len(tcSection.Items)-1].Type == 1 {

			list := &TcSectionItem{Type: tcSectionItem.Type}

			tcSection.Items = append(tcSection.Items, list)
		}

		list := tcSection.Items[len(tcSection.Items)-1]

		if tcSectionItem.Type == 2 {

			list.NumList = append(list.NumList, tcSectionItem)
		} else if tcSectionItem.Type == 3 {

			list.List = append(list.List, tcSectionItem)
		}
	}
}

type Tc struct {
	Sections []*TcSection `jon:"sections"`
}

type TcSection struct {
	Title string           `json:"title"`
	Items []*TcSectionItem `json:"items"`
}

type TcSectionItem struct {
	Type int    `json:"-"`
	Msg  string `json:"msg"`

	NumList []*TcSectionItem `json:"num_list,omitempty"`
	List    []*TcSectionItem `json:"list,omitempty"`
}
