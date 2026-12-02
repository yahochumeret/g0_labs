package tasks

import "fmt"

// Task4 демонстрирует работу со срезами
func Task4() {
	// 1. Массив-основа
	arr := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("Исходный массив: %v\n", arr)

	// 2. Создаём срез из массива
	slice := arr[1:4] // элементы с индексами 1, 2, 3
	fmt.Printf("Срез arr[1:4]: %v (длина %d, ёмкость %d)\n",
		slice, len(slice), cap(slice))

	// 3. Срез всего массива
	fullSlice := arr[:]
	fmt.Printf("Срез arr[:]: %v\n", fullSlice)

	// 4. Добавление элементов (append)
	fmt.Println("\n--- Добавление ---")
	numbers := []int{10, 20, 30}
	fmt.Printf("Исходный срез: %v\n", numbers)

	numbers = append(numbers, 40)
	fmt.Printf("После append(40): %v\n", numbers)

	numbers = append(numbers, 50, 60, 70)
	fmt.Printf("После append(50, 60, 70): %v\n", numbers)

	// 5. Удаление элементов
	fmt.Println("\n--- Удаление ---")
	// Удаляем элемент по индексу 2 (значение 30)
	index := 2
	numbers = append(numbers[:index], numbers[index+1:]...)
	fmt.Printf("После удаления индекса %d: %v\n", index, numbers)

	// Удаляем первый элемент
	numbers = numbers[1:]
	fmt.Printf("После удаления первого: %v\n", numbers)

	// Удаляем последний
	numbers = numbers[:len(numbers)-1]
	fmt.Printf("После удаления последнего: %v\n", numbers)

	// 6. Копирование срезов
	fmt.Println("\n--- Копирование ---")
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, len(src))
	copied := copy(dst, src)
	fmt.Printf("Скопировано %d элементов: %v\n", copied, dst)
}
