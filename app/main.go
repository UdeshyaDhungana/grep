package main

import (
	"fmt"
	"io"
	"os"

	"github.com/codecrafters-io/grep-starter-go/app/nfa"
	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/tokenizer"
)

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	if len(os.Args) < 3 || os.Args[1] != "-E" {
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n")
		os.Exit(2) // 1 means no lines were selected, >1 means error
	}

	pattern := os.Args[2]

	line, err := io.ReadAll(os.Stdin) // assume we're only dealing with a single line
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read input text: %v\n", err)
		os.Exit(2)
	}

	ok := matchLine(line, pattern)

	// Use this for debugging
	// ok := matchLine([]byte("I see 1 cat"), `^I see \d+ (cat|dog)s?$`)

	if !ok {
		os.Exit(1)
	}

	// default exit code is 0 which means success
}

func matchLine(line []byte, pattern string) bool {

	tokens := tokenizer.Tokenize(pattern)

	matchExpressions, withStartAnchor, withEndAnchor := parser.Parse(tokens, nil)

	nfas := []*nfa.NFA{}

	for _, matchExpression := range matchExpressions {
		currentNFA := matchExpression.NFA()
		nfas = append(nfas, currentNFA)
	}

	finalNFA := nfa.ConcatList(nfas)

	if withStartAnchor {
		return finalNFA.Process(line, withEndAnchor)
	}

	for i := range line {
		if finalNFA.Process(line[i:], withEndAnchor) {
			return true
		}
	}

	return false
}
