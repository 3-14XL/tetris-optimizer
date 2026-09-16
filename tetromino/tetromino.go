package tetromino

import (
	"errors"
	"tetris-optimizer/solver"
)

// Return when a block is not a valid tetromino
var ErrInvalid = errors.New("invalid tetromino")

// Create a structure as a list of 4 filled cells
// with normalized (row, col) coordinates
type Point struct {
	Row, Col int
}
type Tetromino struct {
	Cells []Point
}

// Take 4 lines of 4 characters to returns
// a validated, normalized Tetromino
func Parse(lines []string) (Tetromino, error) {
	if len(lines) != 4 {
		return Tetromino{}, ErrInvalid
	}

	var cells []Point
	for row, line := range lines {
		if len(line) != 4 {
			return Tetromino{}, ErrInvalid
		}
		for col, char := range line {
			switch char {
			case '#':
				cells = append(cells, Point{Row: row, Col: col})
			case '.':
				// empty cell, allowed
			default:
				return Tetromino{}, ErrInvalid
			}
		}
	}

	// A tetromino must have exactly 4 filled cells
	if len(cells) != 4 {
		return Tetromino{}, ErrInvalid
	}

	// Connectivity: count edge-adjacent pairs. A valid tetromino has at
	// least 3 undirected connections between its 4 cells
	if connections(cells) < 3 {
		return Tetromino{}, ErrInvalid
	}

	return Tetromino{Cells: normalize(cells)}, nil
}

// Count the number of edge-adjacent (horizontal
// or vertical) pairs among the given cells
func connections(cells []Point) int {
	count := 0
	for index := 0; index < len(cells); index++ {
		for nextIndex := index + 1; nextIndex < len(cells); nextIndex++ {
			dRow := cells[index].Row - cells[nextIndex].Row
			dCol := cells[index].Col - cells[nextIndex].Col
			if abs(dRow)+abs(dCol) == 1 {
				count++
			}
		}
	}
	return count
}

// Shift all cells so the minimum row and column become 0
func normalize(cells []Point) []Point {
	minRow, minCol := cells[0].Row, cells[0].Col
	for _, point := range cells {
		if point.Row < minRow {
			minRow = point.Row
		}
		if point.Col < minCol {
			minCol = point.Col
		}
	}

	out := make([]Point, len(cells))
	for index, point := range cells {
		out[index] = Point{Row: point.Row - minRow, Col: point.Col - minCol}
	}
	return out
}

func abs(number int) int {
	if number < 0 {
		return -number
	}
	return number
}

// Convert the final square from [][]byte to string for display
func FormatTetrominoSquare(square [][]byte) string {
	var result string
	for _, row := range square {
		result += string(row) + "\n"
	}
	return result
}

// Convert [][]byte to [][]solver.Point for display
// characters in the final square, not its ASCII values
func ConvertTetrominoToPoints(tetrominoList []Tetromino) [][]solver.Point {
	var pointsList [][]solver.Point
	for _, tetro := range tetrominoList {
		var points []solver.Point
		for _, block := range tetro.Cells {
			points = append(points, solver.Point{
				Row: block.Row,
				Col: block.Col,
			})
		}
		pointsList = append(pointsList, points)
	}
	return pointsList
}
