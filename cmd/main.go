package main

import (
	"fmt"

	"task1.2.2/pkg/utils"
)

func main() {
	text := "abc"
	count := utils.CountChars(text)

	fmt.Printf("Строка: %s, байт: %d\n", text, count)
}
