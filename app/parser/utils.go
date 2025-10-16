package parser

import matchexpression "github.com/codecrafters-io/grep-starter-go/app/match_expression"

func ApplyQuantifierToPreviousExpression(expressionsSoFar []matchexpression.Expression, min, max int) []matchexpression.Expression {
	if len(expressionsSoFar) == 0 {
		panic("Quantifier applied to previous expression but no previous expression was found")
	}

	// Get the last one
	lastExpression := expressionsSoFar[len(expressionsSoFar)-1]

	// Remove the last one from the list
	expressionsSoFar = expressionsSoFar[:len(expressionsSoFar)-1]

	// Add the quantifier expression including the last expression within it
	expressionsSoFar = append(expressionsSoFar, &matchexpression.Quantifier{
		Minimum:         min,
		Maximum:         max,
		MatchExpression: lastExpression,
	})

	return expressionsSoFar
}
