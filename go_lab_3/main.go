package main

import (
	"fmt"
	"lab3-packages-slices/tasks"
)

func main() {
	fmt.Println("=== Лабораторная работа №3 ===")

	fmt.Println("\n--- Задание 1: Факториал ---")
	tasks.Task1()

	fmt.Println("\n--- Задание 2: Переворот строки ---")
	tasks.Task2()

	fmt.Println("\n--- Задание 3: Массив из 5 чисел ---")
	tasks.Task3()

	fmt.Println("\n--- Задание 4: Срез из массива ---")
	tasks.Task4()

	fmt.Println("\n--- Задание 5: Самая длинная строка ---")
	tasks.Task5()
}
