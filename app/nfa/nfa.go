package nfa

import "github.com/google/uuid"

type StateID string

type Transition struct {
	// If a symbol satisfies the function, there exists a transition
	SymbolFunc func(symbol byte) bool
	To         StateID
}

type State struct {
	ID          StateID
	Transitions []Transition
	IsAccepting bool
}

type NFA struct {
	States map[StateID]*State
	Start  StateID
}

func New() *NFA {
	return &NFA{States: make(map[StateID]*State)}
}

func (n *NFA) AddState(isAccepting bool) StateID {
	id := uuid.New()
	n.States[StateID(id.String())] = &State{ID: StateID(id.String()), IsAccepting: isAccepting}
	return StateID(id.String())
}

func (n *NFA) AddTransition(from, to StateID, symbolFunc func(symbol byte) bool) {
	s := n.States[from]
	s.Transitions = append(s.Transitions, Transition{SymbolFunc: symbolFunc, To: to})
}

func (n *NFA) EpsilonClosure(startStates []StateID) map[StateID]bool {
	// Set to store all states reachable via epsilon transitions
	reachable := make(map[StateID]bool)

	// Recursive helper to explore epsilon transitions
	var visit func(StateID)
	visit = func(current StateID) {
		if reachable[current] {
			return // already visited
		}

		reachable[current] = true

		// Follow all epsilon transitions from the current state
		if n.States[current].Transitions != nil {
			for _, transition := range n.States[current].Transitions {
				if transition.SymbolFunc == nil {
					visit(transition.To)
				}
			}
		}
	}

	// Start DFS from each initial state
	for _, stateID := range startStates {
		visit(stateID)
	}

	return reachable
}

func (n *NFA) IsAccepting(stateID StateID) bool {
	state := n.States[stateID]
	return state.IsAccepting
}

func (n *NFA) Process(inputText []byte, withEndAnchor bool) bool {
	currentStates := n.EpsilonClosure([]StateID{n.Start})

	for _, ch := range inputText {

		stateIdsToDelete := []StateID{}

		// We are in the middle of the text, so if are in accepting state
		// it should come without endAnchor
		for currentState := range currentStates {
			if !withEndAnchor && n.IsAccepting(currentState) {
				return true
			}
		}

		next := make(map[StateID]bool)

		// collect reachable states
		for stateID := range currentStates {
			state := n.States[stateID]

			if len(state.Transitions) == 0 {
				stateIdsToDelete = append(stateIdsToDelete, stateID)
			}

			for _, t := range state.Transitions {
				if t.SymbolFunc != nil && t.SymbolFunc(ch) {
					next[t.To] = true
				}
			}
		}

		for _, stateIdToDelete := range stateIdsToDelete {
			delete(currentStates, stateIdToDelete)
		}

		// Compute epsilon-closure of next states
		if len(next) == 0 {
			return false // no transition possible — fail early
		}

		var nextSlice []StateID

		for id := range next {
			nextSlice = append(nextSlice, id)
		}

		currentStates = n.EpsilonClosure(nextSlice)
	}

	// accept if any current state is accepting
	// Every text in inputText will have been processed by now, so endAnchor will play no role here
	for stateID := range currentStates {
		if n.States[stateID].IsAccepting {
			return true
		}
	}

	return false
}
