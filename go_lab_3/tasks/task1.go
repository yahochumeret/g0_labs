package tasks

import (
	"fmt"
	"lab3-packages-slices/mathutils"
)

// Task1 вычисляет факториал введённого числа
func Task1() {
	var n int
	fmt.Print("Введите число для вычисления факториала: ")
	fmt.Scan(&n)

	result, err := mathutils.Factorial(n)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Printf("Факториал %d! = %d\n", n, result)
}
