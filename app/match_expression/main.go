package matchexpression

import (
	"fmt"

	"github.com/codecrafters-io/grep-starter-go/app/nfa"
	"github.com/codecrafters-io/grep-starter-go/app/tokenizer"
)

type Expression interface {
	NFA() *nfa.NFA
}

type StartAnchor struct {
	MatchExpression Expression
}

func (a *StartAnchor) NFA() {

}

type EndAnchor struct {
	MatchExpression Expression
}

func (a *EndAnchor) NFA() {

}

type Alternation struct {
	Options []Expression
}

func (a *Alternation) NFA() {

}

type PositiveGroup struct {
	ListOfMatches []SingleCharacter
}

func (a *PositiveGroup) NFA() {

}

type NegativeGroup struct {
	ListOfAvoids []SingleCharacter
}

func (a *NegativeGroup) NFA() {

}

type Quantifier struct {
	Minimum         int
	Maximum         int
	MatchExpression Expression
}

func (a *Quantifier) NFA() {

}

// Encompasses alphanumeric/digits/literal
type SingleCharacter struct {
	Token tokenizer.Token
}

func (a *SingleCharacter) NFA() *nfa.NFA {
	nfa := nfa.New()

	startState := nfa.AddState(false)
	endState := nfa.AddState(true)

	nfa.AddTransition(startState, endState, func(symbol byte) bool {
		switch a.Token.Type {
		case tokenizer.Digit:
			return symbol >= '0' && symbol <= '9'
		case tokenizer.AlphaNumeric:
			return (symbol >= 'a' && symbol <= 'z') || (symbol >= 'A' && symbol <= 'Z') || (symbol > '0' && symbol <= '9') || (symbol == '_')
		case tokenizer.Literal:
			if len(a.Token.Character) == 0 {
				panic("Literal token has empty character")
			}
			// This creates a dependency that this program cannot process non-ascii encoding
			return symbol == a.Token.Character[0]
		default:
			panic(fmt.Sprintf("Cannot convert SingleCharacter to NFA. Character: (%s)", a.Token.Character))
		}
	})

	return nfa
}
