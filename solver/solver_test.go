package solver

import "testing"

func TestSolverFindsSmallestBoard(t *testing.T) {
	pieces := [][]Point{
		{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}},
		{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}},
	}

	board := Solver(pieces)
	if len(board) != 4 {
		t.Fatalf("expected the minimum 4x4 board, got %dx%d", len(board), len(board[0]))
	}
}

func TestSolverFindSmallestBoardValidPlacement(t *testing.T) {
	pieces := [][]Point{
		{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}},
		{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}},
	}

	board := Solver(pieces)

	counts := map[byte]int{}
	for _, row := range board {
		for _, cell := range row {
			counts[cell]++
		}
	}
	if counts['A'] != 4 || counts['B'] != 4 {
		t.Fatalf("pieces were not placed exactly once: %#v", counts)
	}
}
