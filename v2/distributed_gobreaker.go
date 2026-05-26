package gobreaker

import (
	"errors"
	"time"
)

var (
	// ErrNoSharedStore is returned when there is no shared store.
	ErrNoSharedStore = errors.New("no shared store")
	// ErrNoSharedState is returned when there is no shared state.
	ErrNoSharedState = errors.New("no shared state")
)

// SharedState represents the shared state of DistributedCircuitBreaker.
type SharedState struct {
	State      State     `json:"state"`
	Generation uint64    `json:"generation"`
	Age        uint64    `json:"age"`
	Counts     Counts    `json:"counts"`
	Buckets    []Counts  `json:"buckets"`
	Start      time.Time `json:"start"`
	Expiry     time.Time `json:"expiry"`
}

// SharedDataStore stores the shared state of DistributedCircuitBreaker.
type SharedDataStore interface {
	Lock(name string) error
	Unlock(name string) error
	GetData(name string) ([]byte, error)
	SetData(name string, data []byte) error
}

// DistributedCircuitBreaker extends CircuitBreaker with SharedDataStore.
type DistributedCircuitBreaker[T any] struct {
	*CircuitBreaker[T]
	store SharedDataStore
}

// NewDistributedCircuitBreaker returns a new DistributedCircuitBreaker.
func NewDistributedCircuitBreaker[T any](store SharedDataStore, settings Settings) (dcb *DistributedCircuitBreaker[T], err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

const (
	mutexTimeout  = 5 * time.Second
	mutexWaitTime = 500 * time.Millisecond
)

func (dcb *DistributedCircuitBreaker[T]) mutexKey() string { _ = "STUB: not implemented"; return "" }

func (dcb *DistributedCircuitBreaker[T]) lock() error { _ = "STUB: not implemented"; return nil }

func (dcb *DistributedCircuitBreaker[T]) unlock() error { _ = "STUB: not implemented"; return nil }

func (dcb *DistributedCircuitBreaker[T]) sharedStateKey() string {
	_ = "STUB: not implemented"
	return ""
}

func (dcb *DistributedCircuitBreaker[T]) getSharedState() (SharedState, error) {
	_ = "STUB: not implemented"
	return *new(SharedState), nil
}

func (dcb *DistributedCircuitBreaker[T]) setSharedState(state SharedState) error {
	_ = "STUB: not implemented"
	return nil
}

func (dcb *DistributedCircuitBreaker[T]) inject(shared SharedState) {
	_ = "STUB: not implemented"
	return
}

func copyBuckets(buckets []Counts) []Counts { _ = "STUB: not implemented"; return nil }

func (dcb *DistributedCircuitBreaker[T]) extract() SharedState {
	_ = "STUB: not implemented"
	return *new(SharedState)
}

// State returns the State of DistributedCircuitBreaker.
func (dcb *DistributedCircuitBreaker[T]) State() (state State, err error) {
	_ = "STUB: not implemented"
	return *new(State), nil
}

// Execute runs the given request if the DistributedCircuitBreaker accepts it.
func (dcb *DistributedCircuitBreaker[T]) Execute(req func() (T, error)) (t T, err error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}
