package matchexpression

import (
	"fmt"

	"github.com/codecrafters-io/grep-starter-go/app/tokenizer"
)

func getSymbolCompliantFunction(token tokenizer.Token) func(symbol byte) bool {
	return func(symbol byte) bool {
		switch token.Type {
		case tokenizer.Digit:
			return symbol >= '0' && symbol <= '9'
		case tokenizer.AlphaNumeric:
			return (symbol >= 'a' && symbol <= 'z') || (symbol >= 'A' && symbol <= 'Z') || (symbol > '0' && symbol <= '9') || (symbol == '_')
		case tokenizer.Literal:
			if len(token.Character) == 0 {
				panic("Literal token has empty character")
			}
			// This creates a dependency that this program cannot process non-ascii encoding
			return symbol == token.Character[0]
		case tokenizer.WildCardDot:
			return true
		default:
			panic(fmt.Sprintf("Cannot return symbol compliant function. Character: (%s)", token.Character))
		}
	}
}

func IsSingleCharacterToken(token tokenizer.Token) bool {
	tokenType := token.Type
	return (tokenType == tokenizer.Literal) || (tokenType == tokenizer.AlphaNumeric) ||
		(tokenType == tokenizer.Digit) || (tokenType == tokenizer.WildCardDot)
}
