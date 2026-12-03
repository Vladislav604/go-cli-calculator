package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// calculate проверяет выражение из трёх частей и возвращает результат.
func calculate(parts []string) (float64, error) {
	if len(parts) != 3 {
		return 0, fmt.Errorf("нужно три части: число + число или число - число (с пробелами)")
	}
	a, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || math.IsNaN(a) || math.IsInf(a, 0) {
		return 0, fmt.Errorf("первое число некорректно: %q", parts[0])
	}
	b, err := strconv.ParseFloat(parts[2], 64)
	if err != nil || math.IsNaN(b) || math.IsInf(b, 0) {
		return 0, fmt.Errorf("второе число некорректно: %q", parts[2])
	}
	var result float64
	switch parts[1] {
	case "+":
		result = a + b
	case "-":
		result = a - b
	default:
		return 0, fmt.Errorf("неизвестная операция %q: доступны только + и -", parts[1])
	}
	if math.IsInf(result, 0) {
		return 0, fmt.Errorf("результат слишком большой")
	}
	return result, nil
}

// run отделяет ввод и вывод от точки входа: это упрощает тестирование.
func run(args []string, input io.Reader, output, errorOutput io.Writer) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			fmt.Fprintln(output, "Запуск: calc.exe 8 + 7\nБез аргументов: интерактивный режим. Выход: exit.\nДоступны + и -. Между частями нужны пробелы. Дроби: 1.5.")
			return 0
		}
		result, err := calculate(args)
		if err != nil {
			fmt.Fprintln(errorOutput, "Ошибка:", err)
			return 1
		}
		fmt.Fprintln(output, result)
		return 0
	}

	fmt.Fprintln(output, "Калькулятор: + и -. Пример: 8 + 7. Дроби: 1.5. Выход: exit.")
	scanner := bufio.NewScanner(input)
	for {
		fmt.Fprint(output, "> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "exit" {
			return 0
		}
		if line == "" {
			continue
		}
		result, err := calculate(strings.Fields(line))
		if err != nil {
			fmt.Fprintln(errorOutput, "Ошибка:", err)
			continue
		}
		fmt.Fprintln(output, result)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(errorOutput, "Ошибка чтения:", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
