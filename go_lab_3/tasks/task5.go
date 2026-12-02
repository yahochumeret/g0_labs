package tasks

import (
	"fmt"
	"lab3-packages-slices/stringutils"
)

// Task5 находит самую длинную строку в срезе
func Task5() {
	// Срез строк
	words := []string{
		"hi",
		"клещи",
		"лень",
		"клещ роял",
		"чо",
		"sad((",
	}

	fmt.Println("Срез строк:")
	for i, w := range words {
		fmt.Printf("  [%d] %q (длина %d)\n", i, w, len(w))
	}

	longest := stringutils.Longest(words)
	fmt.Printf("\nСамая длинная строка: %q (длина %d)\n", longest, len(longest))

	// Ручной поиск (для сравнения)
	fmt.Println("\n--- Ручной поиск ---")
	maxLen := 0
	maxWord := ""
	for _, w := range words {
		if len(w) > maxLen {
			maxLen = len(w)
			maxWord = w
		}
	}
	fmt.Printf("Максимум: %q (%d символов)\n", maxWord, maxLen)
}
