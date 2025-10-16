package parser

import (
	"fmt"

	matchexpression "github.com/codecrafters-io/grep-starter-go/app/match_expression"
	"github.com/codecrafters-io/grep-starter-go/app/tokenizer"
)

// Match Expressions

func Parse(tokens []tokenizer.Token, previous matchexpression.Expression) ([]matchexpression.Expression, bool, bool) {

	withStartAnchor := false
	withEndAnchor := false

	expressionsSoFar := []matchexpression.Expression{}

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch token.Type {
		// Single Character tokens
		case tokenizer.AlphaNumeric, tokenizer.Digit, tokenizer.Literal, tokenizer.WildCardDot:
			expressionsSoFar = append(expressionsSoFar, &matchexpression.SingleCharacter{
				Token: token,
			})
		case tokenizer.OpenPositiveGroup:
			positiveGroupExpression, n := ParsePositiveGroupExpression(tokens[i+1:])
			expressionsSoFar = append(expressionsSoFar, positiveGroupExpression)
			i += n
		case tokenizer.OpenNegativeGroup:
			negativeGroupExpression, n := ParseNegativeGroupExpression(tokens[i+1:])
			expressionsSoFar = append(expressionsSoFar, negativeGroupExpression)
			i += n
		case tokenizer.StartAnchor:
			withStartAnchor = true
		case tokenizer.EndAnchor:
			if i != len(tokens)-1 {
				panic("End anchor is not at the end of the pattern")
			}
			withEndAnchor = true
		case tokenizer.KleenePlus:
			ApplyQuantifierToPreviousExpression(expressionsSoFar, 1, -1)
		case tokenizer.ZeroOrOne:
			ApplyQuantifierToPreviousExpression(expressionsSoFar, 0, 1)
		default:
			panic(fmt.Sprintf("Token type not handled. Type: %d", token.Type))
		}
	}

	return expressionsSoFar, withStartAnchor, withEndAnchor
}

// ParsePositiveGroupExpression returns a positive group expression and the number of tokens consumed
func ParsePositiveGroupExpression(tokens []tokenizer.Token) (*matchexpression.PositiveGroup, int) {
	positiveGroup := &matchexpression.PositiveGroup{}
	i := 0

	for tokens[i].Type != tokenizer.CloseGroup {
		if tokens[i].Type != tokenizer.Literal {
			panic("Positive character group has other than literal token")
		}

		positiveGroup.ListOfMatches = append(positiveGroup.ListOfMatches, matchexpression.SingleCharacter{
			Token: tokens[i],
		})

		i++
	}

	// One for ']' as well
	return positiveGroup, i + 1
}

// ParseNegativeGroupExpression returns a positive group expression and the number of tokens consumed
func ParseNegativeGroupExpression(tokens []tokenizer.Token) (*matchexpression.NegativeGroup, int) {
	negativeGroup := &matchexpression.NegativeGroup{}
	i := 0

	for tokens[i].Type != tokenizer.CloseGroup {
		if tokens[i].Type != tokenizer.Literal {
			panic("Positive character group has other than literal token")
		}

		negativeGroup.ListOfAvoids = append(negativeGroup.ListOfAvoids, matchexpression.SingleCharacter{
			Token: tokens[i],
		})

		i++
	}

	// One for ']' as well
	return negativeGroup, i + 1
}
