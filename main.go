package main

import (
	"fmt"
	"os"
	"tetris-optimizer/parser"
	"tetris-optimizer/solver"
	"tetris-optimizer/tetromino"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "ERROR")
		return
	}

	tetrominoFile := os.Args[1]

	// Send the file path to the parser to get the list of tetrominoes
	tetrominoList, parseErr := parser.Parser(tetrominoFile)
	if parseErr != nil {
		fmt.Fprintln(os.Stderr, "ERROR")
		return
	}

	// Convert the list of tetrominoes to the format expected by the solver.
	pointsList := tetromino.ConvertTetrominoToPoints(tetrominoList)

	// Send the converted list to the solver to get the final square and print it.
	tetrominoSquare := solver.Solver(pointsList)
	fmt.Print(tetromino.FormatTetrominoSquare(tetrominoSquare))
}
