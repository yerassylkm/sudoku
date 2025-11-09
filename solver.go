package sudoku

// parseInput — переводит входные строки в двумерный массив чисел.
// '.' превращается в 0, цифры — в int.
func ParseInput(args []string) [][]int {
	board := make([][]int, Size)
	for i := 0; i < Size; i++ {
		board[i] = make([]int, Size)
		for j, ch := range args[i] {
			if ch == '.' {
				board[i][j] = 0
			} else {
				board[i][j] = int(ch - '0')
			}
		}
	}
	return board
}

// canPlace — проверяет, можно ли поставить число num в клетку (row, col).
// Проверяет строку, столбец и 3×3 квадрат.
func CanPlace(board [][]int, row, col, num int) bool {
	for i := 0; i < Size; i++ {
		if board[row][i] == num || board[i][col] == num {
			return false
		}
	}
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == num {
				return false
			}
		}
	}
	return true
}

// findEmpty — возвращает координаты первой пустой клетки (0).
// Если пустых нет, возвращает found = false.
func FindEmpty(board [][]int) (int, int, bool) {
	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			if board[i][j] == 0 {
				return i, j, true
			}
		}
	}
	return -1, -1, false
}

// solveUnique — классическое решение Судоку с backtracking.
// Заполняет доску, если решение существует, и возвращает true.
func SolveUnique(board [][]int) bool {
	row, col, found := FindEmpty(board)
	if !found {
		return true
	}
	for num := 1; num <= 9; num++ {
		if CanPlace(board, row, col, num) {
			board[row][col] = num
			if SolveUnique(board) {
				return true
			}
			board[row][col] = 0
		}
	}
	return false
}

// countClues — считает количество заполненных клеток.
// Минимум 17 подсказок — эмпирическое правило для уникальности решения.
func CountClues(board [][]int) int {
	count := 0
	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			if board[i][j] != 0 {
				count++
			}
		}
	}
	return count
}
