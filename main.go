package main

import (
	"fmt"
	"strconv"
)

func main() {
	initVal := Optional("1")
	tfVal := FlatMap(initVal, strconv.Atoi)
	result := WhenError(tfVal, fallbackInt(-1))

	fmt.Print(result.Value)
}

func fallbackInt(i int) func(err error) (int, error) {
	return func(err error) (int, error) {
		return i, nil
	}
}