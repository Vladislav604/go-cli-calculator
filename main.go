package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// main выбирает способ ввода: аргументы или строки из консоли.
func main() {
	if len(os.Args) > 1 {
		if os.Args[1] == "--help" || os.Args[1] == "-h" {
			fmt.Println("Пример: calc.exe 8 + 7. Без аргументов — ввод примеров. Выход: exit.")
			return
		}
		os.Exit(calculate(os.Args[1:]))
	}

	fmt.Println("Калькулятор: + и -. Пример: 8 + 7. Дроби: 1.5. Выход: exit.")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "exit" {
			return
		}
		if line != "" {
			calculate(strings.Fields(line))
		}
	}
	if scanner.Err() != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения:", scanner.Err())
		os.Exit(1)
	}
}

// calculate печатает ответ и возвращает 0 при успехе, 1 при ошибке.
func calculate(parts []string) int {
	if len(parts) != 3 {
		fmt.Fprintln(os.Stderr, "Ошибка: введите число + число или число - число, с пробелами")
		return 1
	}
	a, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || math.IsNaN(a) || math.IsInf(a, 0) {
		fmt.Fprintln(os.Stderr, "Ошибка: первое число некорректно")
		return 1
	}
	b, err := strconv.ParseFloat(parts[2], 64)
	if err != nil || math.IsNaN(b) || math.IsInf(b, 0) {
		fmt.Fprintln(os.Stderr, "Ошибка: второе число некорректно")
		return 1
	}
	var result float64
	switch parts[1] {
	case "+":
		result = a + b
	case "-":
		result = a - b
	default:
		fmt.Fprintln(os.Stderr, "Ошибка: доступны только + и -")
		return 1
	}
	if math.IsInf(result, 0) {
		fmt.Fprintln(os.Stderr, "Ошибка: результат слишком большой")
		return 1
	}
	fmt.Println(result)
	return 0
}
