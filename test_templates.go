package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
)

func main() {

	test1 := &struct{ Name string }{Name: "sdfdf"}

	const (
		master = `Names: {{template "tst" .}}   {{.Name}}  `
		test   = `tst {{.Name}}  `
	)
	masterTmpl, err := template.New("master").Parse(master)
	if err != nil {
		log.Fatal(err)
	}

	_, err1 := masterTmpl.New("tst").Parse(test)
	if err1 != nil {
		log.Fatal(err1)
	}

	b := bytes.NewBufferString("")

	if err := masterTmpl.Execute(b, test1); err != nil {
		log.Fatal(err)
	}

	fmt.Print(b.String())
}
