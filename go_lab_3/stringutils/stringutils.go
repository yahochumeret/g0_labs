// Package stringutils предоставляет утилиты для работы со строками
package stringutils

import "strings"

// Reverse переворачивает строку (правильно для UTF-8)
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ReverseSimple переворачивает строку (только для ASCII)
func ReverseSimple(s string) string {
	bytes := []byte(s)
	for i, j := 0, len(bytes)-1; i < j; i, j = i+1, j-1 {
		bytes[i], bytes[j] = bytes[j], bytes[i]
	}
	return string(bytes)
}

// Longest возвращает самую длинную строку из среза
func Longest(strings []string) string {
	if len(strings) == 0 {
		return ""
	}

	longest := strings[0]
	for _, s := range strings[1:] {
		if len(s) > len(longest) {
			longest = s
		}
	}
	return longest
}

// ToUpper — бонус: делает строку заглавной
func ToUpper(s string) string {
	return strings.ToUpper(s)
}
