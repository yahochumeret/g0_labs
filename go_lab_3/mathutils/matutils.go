// Package mathutils предоставляет математические утилиты
package mathutils

import "errors"

// Factorial вычисляет факториал числа n (n!)
// Возвращает ошибку для отрицательных чисел
func Factorial(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("факториал не определён для отрицательных чисел")
	}
	if n == 0 || n == 1 {
		return 1, nil
	}

	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result, nil
}

// FactorialBig вычисляет факториал как float64 (для больших чисел)
func FactorialBig(n int) (float64, error) {
	if n < 0 {
		return 0, errors.New("факториал не определён для отрицательных чисел")
	}

	result := 1.0
	for i := 2; i <= n; i++ {
		result *= float64(i)
	}
	return result, nil
}
