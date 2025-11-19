package utils

import (
	"bytes"
	"compress/zlib"
	"io"
	"log"
)


func ValueCompress(value []byte) []byte {

	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write(value)
	w.Close()

	return b.Bytes()
}


func ValueUncompress(value []byte) []byte {

	r, err := zlib.NewReader(bytes.NewReader(value))

	if err != nil {
		log.Fatal(err)
	}


	buf := []byte{}
	if _, err := io.ReadFull(r, buf); err != nil {
		log.Fatal(err)
	}

	return buf
}