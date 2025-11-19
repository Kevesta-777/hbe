package utils

import (
	"fmt"
	"github.com/go-errors/errors"
)

func RecoverPanicError() func() {

	return func() {
		if err := recover(); err != nil {

			fmt.Printf("%s", errors.Wrap(err, 2).ErrorStack())

			return
		}
	}
}
