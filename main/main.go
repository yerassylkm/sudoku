package main

import (
	"fmt"
	"os"

	"sudoku"
)

// -----------------------------------------------------------------------------
// 🧩 ОПИСАНИЕ ПРОГРАММЫ
// Программа решает Судоку, заданное через аргументы командной строки.
// Ввод: 9 строк по 9 символов каждая, где:
//    '.'  — пустая клетка,
//    '1'–'9' — цифры.
//
// Условия задачи:
//  - Проверить корректность исходной доски.
//  - Проверить, что судоку имеет хотя бы 17 подсказок (иначе — "Error").
//  - Найти и вывести решение, если оно единственное.
//  - В противном случае (ошибка формата, меньше 17 подсказок, или некорректная доска) вывести "Error".
// -----------------------------------------------------------------------------

func main() {
	// Проверяем количество аргументов: должно быть ровно 9 строк
	if len(os.Args) != 10 {
		fmt.Println("Error! Less/more than 9 arguments are inputted.")
		return
	}

	args := os.Args[1:]

	// Проверяем формат строк
	for _, line := range args {
		if len(line) != sudoku.Size {
			fmt.Println("Error! Invalid input. One of the arguments has less/more than 9 numbers.")
			return
		}
		for _, ch := range line {
			if !(ch == '.' || (ch >= '1' && ch <= '9')) {
				fmt.Println("Error! Argument values are different from digits and '.'")
				return
			}
		}
	}

	// Парсим вход
	board := sudoku.ParseInput(args)

	// Проверяем, нет ли противоречий в исходных цифрах
	if !sudoku.IsValidBoard(board) {
		fmt.Println("Error! Initial values are invalid.")
		return
	}

	// Проверяем количество заполненных клеток — минимум 17
	clues := sudoku.CountClues(board)
	if clues < 17 {
		// Если меньше 17 подсказок, судоку потенциально имеет несколько решений
		fmt.Println("Error! Potentially, more than one solution.")
		return
	}

	// Пробуем решить
	if sudoku.SolveUnique(board) {
		sudoku.PrintBoard(board)
	} else {
		// Нет решения
		fmt.Println("Error! Cannot solve.")
	}
}
