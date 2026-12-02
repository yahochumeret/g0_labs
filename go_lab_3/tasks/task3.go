package tasks

import "fmt"

// Task3 создаёт массив из 5 целых чисел и выводит его
func Task3() {
	// Объявление массива (фиксированный размер)
	var arr [5]int

	// Заполнение значениями
	arr[0] = 10
	arr[1] = 20
	arr[2] = 30
	arr[3] = 40
	arr[4] = 50

	// Вывод через цикл
	fmt.Println("Массив (по индексам):")
	for i, v := range arr {
		fmt.Printf("  arr[%d] = %d\n", i, v)
	}

	// Вывод одной строкой
	fmt.Printf("\nВесь массив: %v\n", arr)
	fmt.Printf("Длина массива: %d\n", len(arr))
	fmt.Printf("Тип: %T\n", arr)

	// Литерал массива (сразу с значениями)
	literals := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("\nЛитерал: %v\n", literals)

	// Автоматический размер
	auto := [...]int{100, 200, 300}
	fmt.Printf("Авторазмер: %v (длина %d)\n", auto, len(auto))
}
