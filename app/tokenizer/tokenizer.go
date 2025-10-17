package tokenizer

import (
	"fmt"
)

const (
	// Single Matches
	Literal = iota
	Digit
	AlphaNumeric
	WildCardDot
	// Character Groups
	OpenPositiveGroup
	OpenNegativeGroup
	CloseGroup
	// Start and End Anchors
	StartAnchor
	EndAnchor
	// Grouping
	OpenParenthesis
	CloseParenthesis
	// Alternation
	Alternation
	// Quantifiers
	QuantifierStart
	QuantifierEnd
	KleenePlus
	KleeneStar
	ZeroOrOne
	// Extras
	Comma
)

type Token struct {
	Type      int
	Character string
}

func Tokenize(pattern string) []Token {
	tokens := []Token{}

	for i := 0; i < len(pattern); i++ {
		currentCharacter := pattern[i]

		switch pattern[i] {
		case '^':
			tokens = append(tokens, Token{Type: StartAnchor})
		case '$':
			tokens = append(tokens, Token{Type: EndAnchor})
		case '(':
			tokens = append(tokens, Token{Type: OpenParenthesis})
		case ')':
			tokens = append(tokens, Token{Type: CloseParenthesis})
		case '|':
			tokens = append(tokens, Token{Type: Alternation})
		case ']':
			tokens = append(tokens, Token{Type: CloseGroup})
		case '{':
			tokens = append(tokens, Token{Type: QuantifierStart})
		case '}':
			tokens = append(tokens, Token{Type: QuantifierEnd})
		case '+':
			tokens = append(tokens, Token{Type: KleenePlus})
		case '*':
			tokens = append(tokens, Token{Type: KleeneStar})
		case '?':
			tokens = append(tokens, Token{Type: ZeroOrOne})
		case '.':
			tokens = append(tokens, Token{Type: WildCardDot})
		case '[':
			// See next character for Negative group case
			if i == len(pattern)-1 {
				panic(fmt.Sprintf("[ character at last. Pattern: %s", pattern))
			}
			nextCharacter := pattern[i+1]
			if nextCharacter == '^' {
				tokens = append(tokens, Token{Type: OpenNegativeGroup})
				i += 1
				continue
			}
			tokens = append(tokens, Token{Type: OpenPositiveGroup})
		case '\\':
			if i == len(pattern)-1 {
				panic(fmt.Sprintf("Slash character at last. Pattern: %s", pattern))
			}
			nextCharacter := pattern[i+1]
			switch nextCharacter {
			case 'w':
				tokens = append(tokens, Token{Type: AlphaNumeric})
				i += 1
			case 'd':
				tokens = append(tokens, Token{Type: Digit})
				i += 1
			case '\\':
				tokens = append(tokens, Token{Type: Literal, Character: "\\"})
			default:
				panic(fmt.Sprintf("Unknown escape sequence provided. Pattern: %s", pattern))
			}
		default:
			tokens = append(tokens, Token{Type: Literal, Character: string(currentCharacter)})
		}
	}

	return tokens
}
