package parser

import (
	"bufio"
	"errors"
	"io"
	"os"

	"tetris-optimizer/tetromino"
)

// Initiate an ErrFormat global variable to return invalid layout of a file
var ErrFormat = errors.New("bad file format")

const maxTetrominoes = 26

// ParseFile reads the file at path and returns the list of tetrominoes
// it contains or returns an error if the file cannot be read or if the
// content does not respect the expected format
func Parser(path string) ([]tetromino.Tetromino, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	blocks, err := splitBlocks(file)
	if err != nil {
		return nil, err
	}

	// At least one tetromino is expected
	if len(blocks) == 0 {
		return nil, ErrFormat
	}
	// The output identifies pieces with uppercase Latin letters A through Z
	if len(blocks) > maxTetrominoes {
		return nil, ErrFormat
	}

	tetrominoes := make([]tetromino.Tetromino, 0, len(blocks))
	for _, block := range blocks {
		tetromino, err := tetromino.Parse(block)
		if err != nil {
			return nil, err
		}
		tetrominoes = append(tetrominoes, tetromino)
	}

	return tetrominoes, nil
}

// Read the input and groups its lines into 4-line blocks with
// exactly one empty line between consecutive blocks
func splitBlocks(r io.Reader) ([][]string, error) {
	scanner := bufio.NewScanner(r)

	var blocks [][]string
	var current []string

	for scanner.Scan() {
		line := scanner.Text()
		// Scanner removes '\n', but not the preceding '\r' in CRLF files
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}

		if line == "" {
			// A blank line must terminate a full 4-line block
			if len(current) != 4 {
				return nil, ErrFormat
			}
			blocks = append(blocks, current)
			current = nil
			continue
		}

		current = append(current, line)
		// A block must never exceed 4 lines
		if len(current) > 4 {
			return nil, ErrFormat
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Handle the last block if the file does not end with a blank line
	if len(current) > 0 {
		if len(current) != 4 {
			return nil, ErrFormat
		}
		blocks = append(blocks, current)
	}

	return blocks, nil
}
