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
// Limitation: This is not recursive, but enough for the use case for now. So, leaving it as it is.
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

// ParseQuantifierExpression parses the expression of the forms {n}, {n,}, {n,m}
func ParseQuantifierExpression(tokens []tokenizer.Token) (*matchexpression.Quantifier, int) {
	tokensForMin := []tokenizer.Token{}
	tokensForMax := []tokenizer.Token{}
	tokensConsumed := 0
	foundComma := false

	for _, tok := range tokens {
		tokensConsumed++

		if tok.Type == tokenizer.QuantifierEnd {
			break
		}

		if tok.Type == tokenizer.Literal && tok.Character[0] == ',' {
			foundComma = true
			continue
		}

		if tok.Type != tokenizer.Literal || len(tok.Character) == 0 || tok.Character[0] < '0' || tok.Character[0] > '9' {
			panic(fmt.Sprintf("Invalid character '%s' in quantifier", tok.Character))
		}

		if !foundComma {
			tokensForMin = append(tokensForMin, tok)
		} else {
			tokensForMax = append(tokensForMax, tok)
		}
	}

	// Convert rune slices to integers
	toInt := func(toks []tokenizer.Token) (int, bool) {
		if len(toks) == 0 {
			return 0, false
		}
		str := ""
		for _, t := range toks {
			str += t.Character
		}
		val, err := strconv.Atoi(str)
		if err != nil {
			panic(fmt.Sprintf("Invalid number in quantifier: %v", err))
		}
		return val, true
	}

	min, _ := toInt(tokensForMin)
	max, hasMax := toInt(tokensForMax)

	switch {
	case !foundComma:
		// Case: {n}
		return &matchexpression.Quantifier{
			Minimum: min,
			Maximum: min,
		}, tokensConsumed

	case foundComma && !hasMax:
		// Case: {n,}
		return &matchexpression.Quantifier{
			Minimum: min,
			Maximum: -1, // -1 means "unbounded"
		}, tokensConsumed

	default:
		// Case: {n,m}
		return &matchexpression.Quantifier{
			Minimum: min,
			Maximum: max,
		}, tokensConsumed
	}
}
