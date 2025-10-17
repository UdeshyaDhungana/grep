package parser

import (
	"fmt"
	"strconv"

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
			if i != 0 {
				panic("StartAnchor encountered at the middle of token sequence")
			}
			withStartAnchor = true
		case tokenizer.EndAnchor:
			if i != len(tokens)-1 {
				panic("End anchor is not at the end of the pattern")
			}
			withEndAnchor = true
		case tokenizer.OpenParenthesis:
			alternationExpression, n := ParseAlternationExpression(tokens[i+1:])
			expressionsSoFar = append(expressionsSoFar, alternationExpression)
			i += n
		case tokenizer.QuantifierStart:
			quantifierExpression, n := ParseQuantifierExpression(tokens[i+1:])
			ApplyQuantifierToPreviousExpression(expressionsSoFar, quantifierExpression.Minimum, quantifierExpression.Maximum)
			i += n
		case tokenizer.KleenePlus:
			ApplyQuantifierToPreviousExpression(expressionsSoFar, 1, -1)
		case tokenizer.KleeneStar:
			ApplyQuantifierToPreviousExpression(expressionsSoFar, 0, -1)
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

// ParseAlternationExpression returns an alternation character group
// Limitation: This is not recursive
func ParseAlternationExpression(tokens []tokenizer.Token) (*matchexpression.Alternation, int) {
	expressionsSequence := []matchexpression.ExpressionsSequence{}
	currentExpressionSequence := matchexpression.ExpressionsSequence{}
	tokensCount := 0

	for _, tok := range tokens {
		tokensCount += 1
		switch tok.Type {
		case tokenizer.Alternation:
			expressionsSequence = append(expressionsSequence, currentExpressionSequence)
			// Reset current expression sequence
			currentExpressionSequence = matchexpression.ExpressionsSequence{}
		case tokenizer.CloseParenthesis:
			expressionsSequence = append(expressionsSequence, currentExpressionSequence)
			goto loop_end
		default:
			if !matchexpression.IsSingleCharacterToken(tok) {
				panic("Current implementation is unable to handle non-SingleCharacterToken inside alternation expression")
			}
			currentExpressionSequence = append(currentExpressionSequence, &matchexpression.SingleCharacter{
				Token: tok,
			})
		}
	}

loop_end:
	return &matchexpression.Alternation{
		Options: expressionsSequence,
	}, tokensCount
}

// ParseQuantifierExpression returns a quantifier expression group with min and max value
// It is the job of the calling function to assign the appropriate expression to the quantifier expression
func ParseQuantifierExpression(tokens []tokenizer.Token) (*matchexpression.Quantifier, int) {
	tokensForCount := []tokenizer.Token{}
	tokensCounsumed := 0

	for _, tok := range tokens {
		tokensCounsumed += 1
		if tok.Type == tokenizer.QuantifierEnd {
			break
		}
		if tok.Type != tokenizer.Literal || (tok.Character[0] < '0' || tok.Character[0] > '9') {
			panic("Non-literal or non-digit character found inside quantifier")
		}
		tokensForCount = append(tokensForCount, tok)
	}

	countString := ""

	for _, tok := range tokensForCount {
		countString += tok.Character
	}

	count, _ := strconv.Atoi(countString)
	return &matchexpression.Quantifier{
		Minimum: count,
		Maximum: count,
	}, tokensCounsumed
}
