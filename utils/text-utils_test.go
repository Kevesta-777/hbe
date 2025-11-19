package utils

import (
	"fmt"
	"testing"
)

func TestA(t *testing.T) {
	t.Error("Say bye")
	fmt.Println(ConvertDec2Float32ToString(3.4356))
}
