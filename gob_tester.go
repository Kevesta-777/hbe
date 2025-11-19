package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

type Test1 struct {
	TextA string
	Test1 *Test2
}

type Test2 struct {
	QQQ string

	Test3 *Test3
}

type Test3 struct {
	DDD string
}

func main() {

	test1 := &Test1{TextA: "qqq", Test1: nil}

	buff := new(bytes.Buffer)
	enc := gob.NewEncoder(buff)
	err := enc.Encode(test1)

	fmt.Println(err, "data", buff.Bytes())

	dec := gob.NewDecoder(buff)

	test1Dec := &Test1{}

	err2 := dec.Decode(test1Dec)

	fmt.Println(err2, "data dec", test1Dec)

	a := map[int]*Test1{8: &Test1{TextA: "mm"}}

	k := a[9]

	fmt.Println(k)
}
