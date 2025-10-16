package parser

import (
	matchexpression "github.com/codecrafters-io/grep-starter-go/app/match_expression"
	"github.com/codecrafters-io/grep-starter-go/app/tokenizer"
)

// Match Expressions

func Parse(tokens []tokenizer.Token, previous matchexpression.Expression) []matchexpression.Expression {

	matchExpressions := []matchexpression.Expression{}

	for _, token := range tokens {
		switch token.Type {
		// case tokenizer.OpenPositiveGroup:
		// 	return ParsePositiveGroupExpression(tokens[i+1:])
		// case tokenizer.OpenNegativeGroup:
		// 	return ParseNegativeGroupExpression(tokens[i+1:])
		// case tokenizer.EndAnchor:
		// 	return ParseEndAnchorExpression(previous)
		// case tokenizer.OpenParenthesis:
		// 	return ParseAlternationExpression(tokens[i+1:])
		case tokenizer.Digit:
			matchExpressions = append(matchExpressions, &matchexpression.SingleCharacter{
				Token: token,
			})
		default:
			matchExpressions = append(matchExpressions, &matchexpression.SingleCharacter{
				Token: token,
			})
		}
	}

	return matchExpressions
}
