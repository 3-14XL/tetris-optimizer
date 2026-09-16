package tetromino

import (
	"strings"
	"testing"
	"tetris-optimizer/solver"
)

// Verify that the connections function correctly counts edge-adjacent pairs
func TestConnections(t *testing.T) {
	input := []Point{
		{Row: 0, Col: 0},
		{Row: 0, Col: 1},
		{Row: 1, Col: 0},
		{Row: 1, Col: 1},
	}
	expected := 4

	result := connections(input)

	if result != expected {
		t.Errorf("Expected %d connections, got %d", expected, result)
	}
}

// Verify that the normalize function correctly returns the right
// number of tetromino cells
func TestNormalizeCells(t *testing.T) {
	input := []Point{
		{Row: 2, Col: 3},
		{Row: 2, Col: 4},
		{Row: 3, Col: 3},
		{Row: 3, Col: 4},
	}
	expected := []Point{
		{Row: 0, Col: 0},
		{Row: 0, Col: 1},
		{Row: 1, Col: 0},
		{Row: 1, Col: 1},
	}

	result := normalize(input)

	if len(result) != len(expected) {
		t.Fatalf("Expected %d points, got %d", len(expected), len(result))
	}
}

// Verify that the normalize function correctly returns the right points
func TestNormalizePoints(t *testing.T) {
	input := []Point{
		{Row: 2, Col: 3},
		{Row: 2, Col: 4},
		{Row: 3, Col: 3},
		{Row: 3, Col: 4},
	}
	expected := []Point{
		{Row: 0, Col: 0},
		{Row: 0, Col: 1},
		{Row: 1, Col: 0},
		{Row: 1, Col: 1},
	}

	result := normalize(input)

	for i := range result {
		if result[i] != expected[i] {
			t.Errorf("Expected point %v, got %v", expected[i], result[i])
		}
	}
}

// Verify that the abs function correctly computes the absolute value of an integer
func TestAbs(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{input: -5, expected: 5},
		{input: 0, expected: 0},
		{input: 7, expected: 7},
	}

	for _, test := range tests {
		result := abs(test.input)
		if result != test.expected {
			t.Errorf("For input %d, expected %d, got %d", test.input, test.expected, result)
		}
	}
}

// Verify that parsing is not failling
func TestParseCells(t *testing.T) {
	input := strings.Split("....\n.##.\n.##.\n....", "\n")

	_, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed with error: %v", err)
	}
}

// Check if the number of cells matches
func TestMatchCellsNumber(t *testing.T) {
	input := strings.Split("....\n.##.\n.##.\n....", "\n")
	expected := Tetromino{
		Cells: []Point{
			{Row: 0, Col: 0},
			{Row: 0, Col: 1},
			{Row: 1, Col: 0},
			{Row: 1, Col: 1},
		},
	}

	result, _ := Parse(input)

	if len(result.Cells) != len(expected.Cells) {
		t.Fatalf("Expected %d cells, got %d", len(expected.Cells), len(result.Cells))
	}
}

// Check if it returns the right cells matches
func TestMatchCellsAreOK(t *testing.T) {
	input := strings.Split("....\n.##.\n.##.\n....", "\n")
	expected := Tetromino{
		Cells: []Point{
			{Row: 0, Col: 0},
			{Row: 0, Col: 1},
			{Row: 1, Col: 0},
			{Row: 1, Col: 1},
		},
	}

	result, _ := Parse(input)

	for i := range result.Cells {
		if result.Cells[i] != expected.Cells[i] {
			t.Errorf("Expected cell %v, got %v", expected.Cells[i], result.Cells[i])
		}
	}
}

// Check cells parsing
func TestParseToGetCells(t *testing.T) {
	input := strings.Split("....\n.##.\n.##.\n....", "\n")

	_, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed with error: %v", err)
	}
}

// Compare each cell
func TestCompareCells(t *testing.T) {
	input := strings.Split("....\n.##.\n.##.\n....", "\n")
	expected := []Point{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}}

	result, _ := Parse(input)

	for i := range result.Cells {
		if result.Cells[i] != expected[i] {
			t.Errorf("Expected cell %v, got %v", expected[i], result.Cells[i])
		}
	}
}

// Verify that the FormatTetrominoSquare function formats the board correctly
func TestFormatTetrominoSquare(t *testing.T) {
	input := [][]byte{
		{'A', 'A', '.', '.'},
		{'A', 'A', '.', '.'},
		{'.', '.', '.', '.'},
		{'.', '.', '.', '.'},
	}
	expected := "AA..\nAA..\n....\n....\n"

	result := FormatTetrominoSquare(input)

	if result != expected {
		t.Errorf("Expected formatted square:\n%s\nGot:\n%s", expected, result)
	}
}

// Verify that ConvertTetrominoToPoints correctly converts
// the right number of tetrominos to points cells
func TestConvertTetrominoToPointsCells(t *testing.T) {
	input := []Tetromino{
		{
			Cells: []Point{
				{Row: 0, Col: 0},
				{Row: 0, Col: 1},
				{Row: 1, Col: 0},
				{Row: 1, Col: 1},
			},
		},
	}
	expected := [][]Point{
		{
			{Row: 0, Col: 0},
			{Row: 0, Col: 1},
			{Row: 1, Col: 0},
			{Row: 1, Col: 1},
		},
	}

	result := ConvertTetrominoToPoints(input)

	if len(result) != len(expected) {
		t.Fatalf("Expected %d point groups, got %d", len(expected), len(result))
	}
}

// Verify that ConvertTetrominoToPoints correctly converts each point
// of tetrominos to points
func TestConvertTetrominoToPointsPoint(t *testing.T) {
	input := []Tetromino{
		{
			Cells: []Point{
				{Row: 0, Col: 0},
				{Row: 0, Col: 1},
				{Row: 1, Col: 0},
				{Row: 1, Col: 1},
			},
		},
	}
	expected := [][]solver.Point{
		{
			{Row: 0, Col: 0},
			{Row: 0, Col: 1},
			{Row: 1, Col: 0},
			{Row: 1, Col: 1},
		},
	}

	result := ConvertTetrominoToPoints(input)

	for i := range result {
		for j := range result[i] {
			if result[i][j] != expected[i][j] {
				t.Errorf("Expected point %v, got %v", expected[i][j], result[i][j])
			}
		}
	}
}
