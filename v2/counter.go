package gobreaker

// Counts holds the numbers of requests and their successes/failures/exclusions.
// CircuitBreaker clears the internal Counts either
// on the change of the state or at the closed-state intervals.
// Counts ignores the results of the requests sent before clearing.
type Counts struct {
	Requests             uint32
	TotalSuccesses       uint32
	TotalFailures        uint32
	TotalExclusions      uint32
	ConsecutiveSuccesses uint32
	ConsecutiveFailures  uint32
}

func (c *Counts) onRequest() { _ = "STUB: not implemented"; return }

func (c *Counts) onSuccess() { _ = "STUB: not implemented"; return }

func (c *Counts) onFailure() { _ = "STUB: not implemented"; return }

func (c *Counts) onExclusion() { _ = "STUB: not implemented"; return }

func (c *Counts) validRequests() uint32 { _ = "STUB: not implemented"; return 0 }

func (c *Counts) clear() { _ = "STUB: not implemented"; return }

type rollingCounts struct {
	Counts

	age     uint64
	buckets []Counts
}

func newRollingCounts(numBuckets int64) *rollingCounts { _ = "STUB: not implemented"; return nil }

func (rc *rollingCounts) index(age uint64) uint64 { _ = "STUB: not implemented"; return 0 }

func (rc *rollingCounts) current() uint64 { _ = "STUB: not implemented"; return 0 }

func (rc *rollingCounts) onRequest() { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) onSuccess(age uint64) { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) onFailure(age uint64) { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) onExclusion(age uint64) { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) clear() { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) roll() { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) subtract(oldest uint64) { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) grow(age uint64) { _ = "STUB: not implemented"; return }

func (rc *rollingCounts) bucketAt(index int) Counts { _ = "STUB: not implemented"; return *new(Counts) }
