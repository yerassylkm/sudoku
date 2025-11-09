package sudoku

import (
	"fmt"
)

const Size = 9

// isValidBoard — проверяет, нет ли конфликтов на исходной доске.
func IsValidBoard(board [][]int) bool {
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			val := board[r][c]
			if val != 0 {
				board[r][c] = 0
				if !CanPlace(board, r, c, val) {
					board[r][c] = val
					return false
				}
				board[r][c] = val
			}
		}
	}
	return true
}

// printBoard — печатает финальное решение в требуемом формате:
// числа через пробел, строки — построчно.
func PrintBoard(board [][]int) {
	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			fmt.Print(board[i][j])
			if j < Size-1 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
