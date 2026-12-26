package cluster

import (
	"sync"

	cluster_types "github.com/NishanthSpShetty/lignum/cluster/types"
)

// State contains the state of the cluster node.
// It is read and written by the leader election and the follower
// registration goroutines, so every access goes through mu.
type State struct {
	mu                sync.RWMutex
	leader            bool
	connectedToLeader bool
	leaderNode        *cluster_types.Node
}

// state created at app startup
var state *State = &State{}

func (s *State) isLeader() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.leader
}

// markLeader mark this node as leader
func (s *State) markLeader() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leader = true
}

// unmarkLeader marks this node as not a leader
// unlikely sitautaion
func (s *State) unmarkLeader() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leader = false
}

// isConnectedLeader return true if this node is connected to leader
func (s *State) isConnectedLeader() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.connectedToLeader
}

func (s *State) setConnectedToLeader(yes bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connectedToLeader = yes
}

func (s *State) setLeaderNode(leaderNode *cluster_types.Node) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leaderNode = leaderNode
}

func (s *State) getLeader() *cluster_types.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.leaderNode
}
