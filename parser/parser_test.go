package parser

import (
	"strings"
	"testing"
)

func TestSplitBlocksAcceptsLF(t *testing.T) {
	for _, input := range []string{
		"##..\n##..\n....\n....\n",
		"##..\r\n##..\r\n....\r\n....\r\n",
	} {
		blocks, _ := splitBlocks(strings.NewReader(input))
		if len(blocks) != 1 || len(blocks[0]) != 4 {
			t.Fatalf("unexpected blocks: %#v", blocks)
		}
	}
}

func TestSplitBlocksAcceptsCRLF(t *testing.T) {
	for _, input := range []string{
		"##..\n##..\n....\n....\n",
		"##..\r\n##..\r\n....\r\n....\r\n",
	} {
		_, err := splitBlocks(strings.NewReader(input))
		if err != nil {
			t.Fatalf("splitBlocks returned an error: %v", err)
		}

	}
}

func TestSplitBlocksRejectsMalformedSeparators(t *testing.T) {
	input := "##..\n##..\n....\n....\n\n\n##..\n##..\n....\n....\n"
	if _, err := splitBlocks(strings.NewReader(input)); err == nil {
		t.Fatal("splitBlocks accepted two blank separator lines")
	}
}
