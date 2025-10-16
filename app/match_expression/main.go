package matchexpression

import (
	"fmt"
	"slices"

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

func (a *PositiveGroup) NFA() *nfa.NFA {
	nfa := nfa.New()

	startState := nfa.AddState(false)
	endState := nfa.AddState(true)
	nfa.Start = startState

	for _, match := range a.ListOfMatches {
		nfa.AddTransition(startState, endState, getSymbolCompliantFunction(match.Token))
	}

	return nfa
}

type NegativeGroup struct {
	ListOfAvoids []SingleCharacter
}

func (a *NegativeGroup) NFA() *nfa.NFA {
	nfa := nfa.New()

	startState := nfa.AddState(false)
	endState := nfa.AddState(true)
	nfa.Start = startState

	nfa.AddTransition(startState, endState, func(symbol byte) bool {
		avoidList := []byte{}

		for _, avoid := range a.ListOfAvoids {
			if avoid.Token.Type != tokenizer.Literal {
				panic(fmt.Sprintf("NegativeGroup has non-literal token type: %d", avoid.Token.Type))
			}

			avoidList = append(avoidList, avoid.Token.Character[0])
		}

		// Transition is valid if the symbol is not present in the avoidList
		return !slices.Contains(avoidList, symbol)
	})

	return nfa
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

	nfa.Start = startState

	nfa.AddTransition(startState, endState, getSymbolCompliantFunction(a.Token))

	return nfa
}
