package nfa

type StateID int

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
	States    map[StateID]*State
	Start     StateID
	nextState StateID // used internally for assigning new IDs
}

func New() *NFA {
	return &NFA{States: make(map[StateID]*State)}
}

func (n *NFA) AddState(isAccepting bool) StateID {
	id := n.nextState
	n.nextState++
	n.States[id] = &State{ID: id, IsAccepting: isAccepting}
	return id
}

func (n *NFA) AddTransition(from, to StateID, symbolFunc func(symbol byte) bool) {
	s := n.States[from]
	s.Transitions = append(s.Transitions, Transition{SymbolFunc: symbolFunc, To: to})
}

// EpsilonEnclosure is not yet tested
func (n *NFA) EpsilonClosure(states []StateID) map[StateID]bool {
	closure := make(map[StateID]bool)
	var dfs func(StateID)
	dfs = func(id StateID) {
		if closure[id] {
			return
		}
		closure[id] = true
		for _, t := range n.States[id].Transitions {
			if t.SymbolFunc == nil {
				dfs(t.To)
			}
		}
	}
	for _, id := range states {
		dfs(id)
	}
	return closure
}

func (n *NFA) IsAccepting(stateID StateID) bool {
	state := n.States[stateID]
	return state.IsAccepting
}

func (n *NFA) Process(inputText []byte) bool {
	// Step 1: start from epsilon-closure of the start state
	currentStates := n.EpsilonClosure([]StateID{n.Start})

	// Step 2: consume each symbol
	for _, ch := range inputText {

		for currentState := range currentStates {
			if n.IsAccepting(currentState) {
				return true
			}
		}

		next := make(map[StateID]bool)

		// For each active state, collect reachable states
		for stateID := range currentStates {
			state := n.States[stateID]
			for _, t := range state.Transitions {
				if t.SymbolFunc != nil && t.SymbolFunc(ch) {
					next[t.To] = true
				}
			}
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

	// Step 3: accept if any current state is accepting
	for stateID := range currentStates {
		if n.States[stateID].IsAccepting {
			return true
		}
	}
	return false
}
