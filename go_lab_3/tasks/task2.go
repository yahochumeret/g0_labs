package tasks

import (
	"fmt"
	"lab3-packages-slices/stringutils"
)

// Task2 переворачивает введённую строку
func Task2() {
	var s string
	fmt.Print("Введите строку: ")
	fmt.Scan(&s)

	reversed := stringutils.Reverse(s)
	fmt.Printf("Оригинал:   %s\n", s)
	fmt.Printf("Перевёрнуто: %s\n", reversed)

}
