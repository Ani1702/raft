package node

import (
	"sync"
	"time"
)

type State int

const (
	Follower State = iota
	Candidate
	Leader
)

// LogEntry is currently declared in this format56
type LogEntry string

type Raft struct {
	mu sync.Mutex //? In case multiple requests come in from diff. servers

	//* Non-volatile state (eventually saved)
	currentTerm int        //? The current term that the node is in
	votedFor    int        //? The node it voted for in this term (-1 represents no vote)
	log         []LogEntry //? Stores the log entries of the node

	//* Volatile state
	commitIndex int //? Idx of last committed entry
	lastApplied int //? Idx of last log entry applied to state machine

	//* Raft internals
	id    int      //? id of this node
	state State    //? State of the node Leader, Candidate, Follower
	peers []string //? Known peers

	lastHeartbeat time.Time //? Last heartbeat received from leader
}

func NewRaft(id int, peers []string) *Raft {
	return &Raft{
		id:            id,
		peers:         peers,
		state:         Follower,
		votedFor:      -1,
		currentTerm:   0,
		lastHeartbeat: time.Now(),
	}
}
