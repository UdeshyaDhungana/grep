package nfa

// Concat combines two NFAs so that the result accepts strings in L(nfa1)L(nfa2).
func Concat(nfa1, nfa2 *NFA) *NFA {
	// Offset nfa2’s state IDs to avoid collisions
	offset := nfa1.nextState
	for _, s := range nfa2.States {
		newID := s.ID + offset
		newState := &State{
			ID:          newID,
			IsAccepting: s.IsAccepting,
		}
		for _, t := range s.Transitions {
			newState.Transitions = append(newState.Transitions, Transition{
				SymbolFunc: t.SymbolFunc,
				To:         t.To + offset,
			})
		}
		nfa1.States[newID] = newState
	}

	// Connect accept states of nfa1 to start of nfa2 via ε
	for _, s := range nfa1.States {
		if s.IsAccepting {
			s.IsAccepting = false
			nfa1.AddTransition(s.ID, nfa2.Start+offset, nil)
		}
	}

	// Update bookkeeping
	nfa1.nextState += nfa2.nextState

	// nfa1’s accept states are now nfa2’s accept states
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
