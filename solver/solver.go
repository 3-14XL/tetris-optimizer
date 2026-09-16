package solver

type Point struct{ Row, Col int }

// Calculate the smallest square that can hold all
// tetrominoes and return it as a 2D byte slice
func Solver(pieces [][]Point) [][]byte {
	number := len(pieces)

	// Smallest side that could possibly hold all cells
	size := 2
	for size*size < number*4 {
		size++
	}
	for {
		board := makeBoard(size)
		if backtrack(board, pieces, 0) {
			return board
		}
		size++
	}
}

// Initialize a square board of the given size with
// empty characters represented by '.'
func makeBoard(size int) [][]byte {
	byteTab := make([][]byte, size)
	for index := range byteTab {
		byteTab[index] = make([]byte, size)
		for byteIndex := range byteTab[index] {
			byteTab[index][byteIndex] = '.'
		}
	}
	return byteTab
}

// Backtracking function to place pieces on the board
func backtrack(board [][]byte, pieces [][]Point, pieceIndex int) bool {
	if pieceIndex == len(pieces) {
		return true
	}
	letter := byte('A' + pieceIndex)
	size := len(board)

	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			if canPlace(board, pieces[pieceIndex], row, col) {
				place(board, pieces[pieceIndex], row, col, letter)
				if backtrack(board, pieces, pieceIndex+1) {
					return true
				}
				remove(board, pieces[pieceIndex], row, col)
			}
		}
	}
	return false
}

// Check if a piece can be placed on the board at the given row and column
func canPlace(board [][]byte, piece []Point, row, col int) bool {
	size := len(board)
	for _, point := range piece {
		newRow, newCol := row+point.Row, col+point.Col
		if newRow < 0 || newRow >= size || newCol < 0 || newCol >= size {
			return false
		}
		if board[newRow][newCol] != '.' {
			return false
		}
	}
	return true
}

// Place a piece on the board at the given row and column with the specified letter
func place(board [][]byte, piece []Point, row, col int, letter byte) {
	for _, point := range piece {
		board[row+point.Row][col+point.Col] = letter
	}
}

// Replace the piece on the board at the given row and column with '.'
func remove(board [][]byte, piece []Point, row, col int) {
	for _, point := range piece {
		board[row+point.Row][col+point.Col] = '.'
	}
}
