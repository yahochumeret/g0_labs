# Лабораторная работа №3: Пакеты, массивы и срезы

## Описание
Третья лабораторная работа по курсу Go. Демонстрирует:
- Создание собственных пакетов (`mathutils`, `stringutils`)
- Работу с массивами (фиксированный размер)
- Работу со срезами (динамические массивы)
- Операции `append`, `copy`, удаление элементов
- Обработку ошибок (`error`)
- Работу со строками (UTF-8, руны)

## Структура проекта
lab3-packages-slices/
├── README.md
├── go.mod
├── main.go
├── mathutils/
│ └── mathutils.go # Factorial, FactorialBig
├── stringutils/
│ └── stringutils.go # Reverse, Longest, ToUpper
└── tasks/
├── task1.go # Факториал
├── task2.go # Переворот строки
├── task3.go # Массив [5]int
├── task4.go # Срез: append, удаление
└── task5.go # Самая длинная строка
## Запуск
```bash
go mod init lab3-packages-slices
go run main.go