package gobreaker

// TwoStepCircuitBreaker is like CircuitBreaker but instead of surrounding a function
// with the breaker functionality, it only checks whether a request can proceed and
// expects the caller to report the outcome in a separate step using a callback.
type TwoStepCircuitBreaker[T any] struct {
	cb *CircuitBreaker[T]
}

// NewTwoStepCircuitBreaker returns a new TwoStepCircuitBreaker configured with the given Settings.
func NewTwoStepCircuitBreaker[T any](st Settings) *TwoStepCircuitBreaker[T] {
	_ = "STUB: not implemented"
	return nil
}

// Name returns the name of the TwoStepCircuitBreaker.
func (tscb *TwoStepCircuitBreaker[T]) Name() string { _ = "STUB: not implemented"; return "" }

// State returns the current state of the TwoStepCircuitBreaker.
func (tscb *TwoStepCircuitBreaker[T]) State() State {
	_ = "STUB: not implemented"
	return *

	// Counts returns internal counters
	new(State)
}

func (tscb *TwoStepCircuitBreaker[T]) Counts() Counts {
	_ = "STUB: not implemented"
	return *

	// Allow checks if a new request can proceed.
	// If the circuit breaker allow the new request, it returns a callback
	// used to register the error object that the request will return in a separate step.
	// If the circuit breaker does not allow the request, it returns an error.
	new(Counts)
}

func (tscb *TwoStepCircuitBreaker[T]) Allow() (done func(err error), err error) {
	_ = "STUB: not implemented"
	return nil, nil
}
