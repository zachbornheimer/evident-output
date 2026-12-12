package graph

import (
	"runtime"
	"testing"
	"time"
)

// maxRelayChain bounds the chain of the last relay generation: itself, the
// test goroutine that started the first generation, and what started that.
const maxRelayChain = 16

// relayReapSettle is how long the last generation waits for the runtime to
// reap the generations that already exited before its lineage is dumped. A
// dump walks every generation still in the runtime's goroutine list, exited
// or not, so a chain read while the scheduler has not reaped them measures
// reaping, not that an exited generation is dropped.
const relayReapSettle = 2 * time.Second

// A relay is a goroutine that starts its successor and exits, as a
// self-restarting loop does. The successor asks for its lineage while its
// predecessor is still alive, so a dump sees every generation alive once. An
// exited goroutine carries no frame, so it never changes whom a chain
// attributes to: each generation points at its nearest live or pooled-worker
// ancestor, and what the lineage holds follows the goroutines alive however
// many generations have passed. The chain is read from a dump taken after the
// runtime has reaped the generations that already exited. The last generation
// asked while its predecessor was alive, so it is already known and asking
// again would not dump: a fresh dump is what drops the exited generations.
func TestLineageRelayGenerationsStayBounded(t *testing.T) {
	const generations = 2000
	var l lineage
	ready := make(chan GoroutineID)
	hold := make(chan struct{})
	defer close(hold)

	var peakAlive int
	var relay func(n int, handedOver chan struct{})
	relay = func(n int, handedOver chan struct{}) {
		l.chain(CurrentGoroutine(), nil)
		peakAlive = max(peakAlive, runtime.NumGoroutine())
		if handedOver != nil {
			close(handedOver)
		}
		if n == generations {
			ready <- CurrentGoroutine()
			<-hold
			return
		}
		next := make(chan struct{})
		go relay(n+1, next)
		<-next
	}
	before := runtime.NumGoroutine()
	go relay(1, nil)
	last := <-ready
	settleExitedRelayGenerations(before)
	dumpFromANewGoroutine(&l)

	retained := l.retained()
	chain := l.chain(last, nil)
	t.Logf("%d relay generations: retained %d on a peak of %d live goroutines, chain of the last %d", generations, retained, peakAlive, len(chain))
	if limit := 4*peakAlive + 64; retained > limit {
		t.Errorf("the lineage held %d goroutine ids across %d relay generations on at most %d live goroutines (limit %d)",
			retained, generations, peakAlive, limit)
	}
	if len(chain) > maxRelayChain {
		t.Errorf("the chain of the last generation is %d ids long (limit %d): a dump walks every generation that already exited", len(chain), maxRelayChain)
	}
	if len(chain) == 0 || chain[0] != last {
		t.Errorf("the chain of the last generation is %v, want it to start at %d", chain, last)
	}
}

// settleExitedRelayGenerations waits until runtime.NumGoroutine returns to
// the count from before the relay, which is the floor once every generation
// but the last has exited and been reaped, or until relayReapSettle passes.
// The last generation and the goroutine waiting on it are still live, so the
// floor is two above before. A loaded runner reaps exited goroutines late;
// dumping before that reap walks them and the chain measures the runtime,
// not the lineage.
func settleExitedRelayGenerations(before int) {
	floor := before + 2
	deadline := time.Now().Add(relayReapSettle)
	for runtime.NumGoroutine() > floor && time.Now().Before(deadline) {
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
}
