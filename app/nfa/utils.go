package nfa

import (
	"fmt"
	"maps"
)

func Concat(nfa1, nfa2 *NFA) *NFA {
	// record accepting states of nfa1 (before merge)
	formerAcceptingStates := []StateID{}
	for _, s := range nfa1.States {
		if s.IsAccepting {
			formerAcceptingStates = append(formerAcceptingStates, s.ID)
		}
	}

	// record accepting states of nfa2 (so we can re-enable them after merge)
	latterAcceptingStates := []StateID{}
	for _, s := range nfa2.States {
		if s.IsAccepting {
			latterAcceptingStates = append(latterAcceptingStates, s.ID)
		}
	}

	// Merge states from nfa2 into nfa1
	maps.Copy(nfa1.States, nfa2.States)

	// Connect accept states of nfa1 (original ones) to start of nfa2 via ε
	for _, id := range formerAcceptingStates {
		if st, ok := nfa1.States[id]; ok {
			st.IsAccepting = false
			nfa1.AddTransition(id, nfa2.Start, nil)
		}
	}

	// Re-enable the accepting states from nfa2 (now present inside nfa1.States)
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

// Clone clones a NFA and returns a new one
// It re-assigns the IDs
func Clone(src *NFA) *NFA {
	cloned := New()
	idMap := make(map[StateID]StateID)

	// Create cloned states with new IDs
	for _, oldState := range src.States {
		newID := cloned.AddState(oldState.IsAccepting)
		idMap[oldState.ID] = newID
	}

	// Copy transitions (remap IDs)
	for _, oldState := range src.States {
		for _, t := range oldState.Transitions {
			newFrom := idMap[oldState.ID]
			newTo := idMap[t.To]
			cloned.AddTransition(newFrom, newTo, t.SymbolFunc)
		}
	}

	// Set new start
	cloned.Start = idMap[src.Start]

	return cloned
}

// RepeatExactly returns an NFA that accepts exactly n repetitions of e.
// It clones e n times (so states are distinct), concatenates them,
// and ensures only the last repetition's accepting states remain accepting.
func RepeatExactly(e *NFA, n int) *NFA {
	if n <= 0 {
		panic("RepeatExactly: n must be positive")
	}

	// 1) Make n clones of e
	clones := make([]*NFA, 0, n)
	for range n {
		clones = append(clones, Clone(e))
	}

	// 2) Collect accepting state IDs of all but the last clone
	finalIDsToDisable := make([]StateID, 0)
	for i := 0; i < n-1; i++ {
		for _, st := range clones[i].States {
			if st.IsAccepting {
				finalIDsToDisable = append(finalIDsToDisable, st.ID)
			}
		}
	}

	// 3) Concatenate all clones into one NFA
	result := ConcatList(clones) // assumes len(clones) >= 1

	// 4) After concatenation, disable the recorded accepting states on the merged NFA
	for _, id := range finalIDsToDisable {
		if st, ok := result.States[id]; ok {
			st.IsAccepting = false
		}
	}

	return result
}

// RepeatAtleast returns an NFA that accepts at least n repetitions of e.
func RepeatAtLeast(e *NFA, n int) *NFA {
	if n <= 0 {
		panic("RepeatAtLeast: n must be positive")
	}

	// 1) Make n clones of e
	clones := make([]*NFA, 0, n)
	for range n {
		clones = append(clones, Clone(e))
	}

	// 2) Collect accepting state IDs of all but the last clone
	finalIDsToDisable := make([]StateID, 0)
	for i := 0; i < n-1; i++ {
		for _, st := range clones[i].States {
			if st.IsAccepting {
				finalIDsToDisable = append(finalIDsToDisable, st.ID)
			}
		}
	}

	// 3) Concatenate all clones into one NFA
	result := ConcatList(clones)

	// 4) Disable accepting states of all but the last clone
	for _, id := range finalIDsToDisable {
		if st, ok := result.States[id]; ok {
			st.IsAccepting = false
		}
	}

	// 5) Add ε-transitions from last clone's accepting states back to its start
	lastClone := clones[len(clones)-1]
	for _, st := range lastClone.States {
		if st.IsAccepting {
			result.AddTransition(st.ID, lastClone.Start, nil)
		}
	}

	return result
}

func RepeatBetween(e *NFA, min, max int) *NFA {
	if min < 1 || max < 1 || max < min {
		panic(fmt.Sprintf("RepeatBetween: invalid range. Min=%d, Max=%d", min, max))
	}

	result := New()

	initialState := result.AddState(false)
	acceptingState := result.AddState(true)
	result.Start = initialState

	for count := min; count <= max; count++ {
		repeated := RepeatExactly(e, count)

		repeated = Clone(repeated)

		for _, st := range repeated.States {
			result.States[st.ID] = st
		}

		result.AddTransition(initialState, repeated.Start, nil)

		for _, st := range repeated.States {
			if st.IsAccepting {
				result.AddTransition(st.ID, acceptingState, nil)
				st.IsAccepting = false
			}
		}
	}

	return result
}
