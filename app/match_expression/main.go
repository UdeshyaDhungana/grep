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

type ExpressionsSequence []Expression

func (a *ExpressionsSequence) NFA() *nfa.NFA {
	nfas := []*nfa.NFA{}

	for _, expr := range *a {
		nfas = append(nfas, expr.NFA())
	}

	return nfa.ConcatList(nfas)
}

type Alternation struct {
	Options []ExpressionsSequence
}

func (a *Alternation) NFA() *nfa.NFA {
	var optionNFAs []*nfa.NFA

	for _, exprSeq := range a.Options {
		var seqNFAs []*nfa.NFA

		for _, expr := range exprSeq {
			seqNFAs = append(seqNFAs, expr.NFA())
		}

		seqNFA := nfa.ConcatList(seqNFAs)
		optionNFAs = append(optionNFAs, seqNFA)
	}

	return nfa.UnionList(optionNFAs)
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

// NFA provides NFA for Quantified expressions
// We may need to add extra start and end state if any bugs arise in the future
// This one I wrote in pure vibe (Not chatGPT, I just felt it'd work, let's see)
// All these cases can be combined into a single algorithm, but it'd be very hard to read it
// Let's keep code readable
func (a *Quantifier) NFA() *nfa.NFA {
	// Kleene Plus case: Add epsilon transition from all the final states to the initial states
	if a.Minimum == 1 && a.Maximum == -1 {
		expressionNFA := a.MatchExpression.NFA()
		for _, s := range expressionNFA.States {
			if s.IsAccepting {
				expressionNFA.AddTransition(s.ID, expressionNFA.Start, nil)
			}
		}
		return expressionNFA
	}

	// Case of 0/1 (?) : Add epsilon trasition from start state to all final states
	if a.Minimum == 0 && a.Maximum == 1 {
		expressionNFA := a.MatchExpression.NFA()
		for _, s := range expressionNFA.States {
			if s.IsAccepting {
				expressionNFA.AddTransition(expressionNFA.Start, s.ID, nil)
			}
		}
		return expressionNFA
	}

	// Kleene star case
	if a.Minimum == 0 && a.Maximum == -1 {
		expressionNFA := a.MatchExpression.NFA()
		for _, s := range expressionNFA.States {
			// Add empty transitions from start state to all end states
			// And add empty transitions from all end states to start state
			if s.IsAccepting {
				expressionNFA.AddTransition(expressionNFA.Start, s.ID, nil)
				expressionNFA.AddTransition(s.ID, expressionNFA.Start, nil)
			}
		}
		return expressionNFA
	}

	// Minimum == maximum case
	if a.Minimum == a.Maximum {
		return nfa.RepeatExactly(a.MatchExpression.NFA(), a.Minimum)
	}

	// For {n,} case
	if a.Maximum == -1 {
		return nfa.RepeatAtLeast(a.MatchExpression.NFA(), a.Minimum)
	}

	// For {n,m} case
	return nfa.RepeatBetween(a.MatchExpression.NFA(), a.Minimum, a.Maximum)

	return nil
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
