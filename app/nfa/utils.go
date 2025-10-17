package nfa

import (
	"maps"
)

// Concat combines two NFAs so that the result accepts strings in L(nfa1)L(nfa2).
func Concat(nfa1, nfa2 *NFA) *NFA {
	latterAcceptingStates := []StateID{}

	for _, s := range nfa2.States {
		if s.IsAccepting {
			latterAcceptingStates = append(latterAcceptingStates, s.ID)
		}
	}

	// Merge states from nfa2 into nfa1
	maps.Copy(nfa1.States, nfa2.States)

	// Connect accept states of nfa1 to start of nfa2 via ε
	for _, s := range nfa1.States {
		if s.IsAccepting {
			s.IsAccepting = false
			nfa1.AddTransition(s.ID, nfa2.Start, nil)
		}
	}

	// Re-enable the accepting states
	for _, id := range latterAcceptingStates {
		if state, ok := nfa1.States[id]; ok {
			state.IsAccepting = true
		}
	}

	return nfa1
}

func ConcatList(nfas []*NFA) *NFA {
	if len(nfas) == 0 {
		return nil
	}

	if len(nfas) == 1 {
		return nfas[0]
	}

	// Start with the first NFA
	result := nfas[0]

	// Sequentially concatenate
	for i := 1; i < len(nfas); i++ {
		result = Concat(result, nfas[i])
	}

	return result
}

func UnionList(nfas []*NFA) *NFA {
	if len(nfas) == 0 {
		return nil
	}

	if len(nfas) == 1 {
		return nfas[0]
	}

	// Create the result NFA
	result := New()

	// Create new start and accept states
	newStart := result.AddState(false)
	newAccept := result.AddState(true)
	result.Start = newStart

	for _, sub := range nfas {
		// Merge states from sub NFA into result
		maps.Copy(result.States, sub.States)

		// ε-transition from new start → sub.Start
		result.AddTransition(newStart, sub.Start, nil)

		// For each accepting state in the sub NFA
		for _, s := range sub.States {
			if s.IsAccepting {
				s.IsAccepting = false
				result.AddTransition(s.ID, newAccept, nil)
			}
		}
	}

	return result
}
