package graph

import (
	"strings"

	"github.com/zachbornheimer/evident-output/v2/internal/record"
)

// NotStartedSummary is the fixed detail a Task that never ran carries: the
// text is not caller-composed, so every site that settles a Task NotStarted
// spells it the same way. A Task a predecessor stopped adds who stopped it
// (see stopper).
const NotStartedSummary = "not started"

// stopper is the Task, or the collection whose builder failed, that can never
// succeed and so keeps the Tasks After it from running: the root of a chain
// of NotStarted dependents, which all name it. It is a value the node carries,
// so no site recovers it from rendered text.
type stopper struct {
	name  string
	state record.State
}

// summary is the detail of a Task this stopper kept from running.
func (s *stopper) summary() string {
	if s == nil {
		return NotStartedSummary
	}
	return NotStartedSummary + " — " + s.name + " " + strings.ReplaceAll(string(s.state), "_", " ")
}

// stoppedByTask is who stopped the Tasks kept from running by the Task p. A
// p that never ran because something stopped it passes that root on, so its
// dependents repeat it; any other p is the root itself, named in the state it
// ended in.
func stoppedByTask(p *Task) *stopper {
	if p.stoppedBy != nil && p.Rec.State() == record.NotStarted {
		return p.stoppedBy
	}
	return &stopper{name: p.Name, state: p.Rec.State()}
}

// Settle is the one way a Task reaches a terminal state. Every path that
// ends a Task (a caller's verb, a scheduled callback's return, a failed
// predecessor's cascade, a cancelled Confirm, a duplicate declaration,
// Finish's sweep) goes through it, so the bookkeeping a terminal transition
// owes cannot drift between sites:
//
//   - the active phase clears;
//   - every Wait parked on the Task wakes (its Done channel closes);
//   - submitted work that never started releases its hold on the drain;
//   - its collections' tallies move, and every Task parked on it (or on a
//     collection it just resolved) is placed again (see wakeLocked).
//
// Callers own only what differs between paths: the summary, the Problems,
// and where the settled row is committed. What a projection owes a terminal
// transition it learns from the record's listener.
func (g *Graph) Settle(t *Task, state record.State) {
	g.lock()
	defer g.unlock()
	g.settleLocked(t, state)
}

func (g *Graph) settleLocked(t *Task, state record.State) {
	t.Rec.Settle(state)
	t.closeDone()
	if t.gateFor != nil {
		g.concludeGateLocked(t)
		return
	}
	t.Rec.ClearPhase()
	if t.sched.awaitingStart() {
		g.abandonLocked(t)
	}
	g.propagateSettleLocked(t)
}

// Done is the channel that closes when t settles. A Task that has already settled returns a closed channel, and a Task
// nobody waits on keeps none: the channel exists only while a caller is parked on it. A caller selects on it; nothing polls.
func (t *Task) Done() <-chan struct{} {
	if t == nil || record.IsTerminalTask(t.Rec.State()) {
		return closedDone
	}
	if ch := t.done.Load(); ch != nil {
		return *ch
	}
	opened := make(chan struct{})
	if !t.done.CompareAndSwap(nil, &opened) {
		return *t.done.Load()
	}
	if record.IsTerminalTask(t.Rec.State()) {
		t.closeDone()
	}
	return opened
}

// closedDone is the channel a caller of Done gets for a Task that has already settled, so that call allocates nothing.
var closedDone <-chan struct{}

// closedDonePtr marks a channel this Task already closed, so settle and Done cannot both close it.
var closedDonePtr *chan struct{}

func init() {
	ch := make(chan struct{})
	close(ch)
	closedDone = ch
	closedDonePtr = &ch
}

// closeDone wakes every Wait parked on t. A Task nobody waited on has no channel. The pointer swap makes the close happen once
// when settle and Done race.
func (t *Task) closeDone() {
	if t == nil {
		return
	}
	ch := t.done.Load()
	if ch == nil || ch == closedDonePtr {
		return
	}
	if t.done.CompareAndSwap(ch, closedDonePtr) {
		close(*ch)
	}
}

// MarkNotStarted settles t NotStarted: work that will now never run.
func (g *Graph) MarkNotStarted(t *Task) {
	g.lock()
	defer g.unlock()
	g.markNotStartedLocked(t)
}

func (g *Graph) markNotStartedLocked(t *Task) {
	g.markStoppedLocked(t, nil)
}

// markStoppedLocked settles t NotStarted, stopped by by: nil when nothing
// stopped it, so it only never started.
func (g *Graph) markStoppedLocked(t *Task, by *stopper) {
	t.stoppedBy = by
	t.Rec.SetSummary(by.summary())
	g.settleLocked(t, record.NotStarted)
}

// stopperLocked is who a Task that failed predecessor p keeps from running
// answers to: the Task that can never succeed, the earliest such member of a
// collection, or a collection whose builder never declared its members. Nil
// when p names no one.
func (g *Graph) stopperLocked(p Predecessor) *stopper {
	switch {
	case p.task != nil:
		return stoppedByTask(p.task)
	case p.col == nil:
		return nil
	case p.col.tally.stoppedBuilder != nil:
		return p.col.tally.stoppedBuilder.stopper(p.col.Name)
	}
	if m := p.col.tally.firstFailedMember(); m != nil {
		return stoppedByTask(m)
	}
	return nil
}

// abandonLocked releases the scheduler's hold on submitted work that
// settled before it ever started.
func (g *Graph) abandonLocked(t *Task) {
	g.enterPhaseLocked(t, PhaseAbandoned)
	g.sched.work.Done()
}

// FailSequenceFollowers settles NotStarted every step declared after the
// one failed belongs to, in each Sequence it sits under, that has not
// started, Defined or not. A nested Group/Sequence step settles all of its
// members.
//
// Each Sequence remembers the earliest step it already stopped after. A
// failure at or after that step finds nothing new to stop, here or in the
// Sequences above, so k failing members of one step cost one walk, not k.
func (g *Graph) FailSequenceFollowers(failed *Task) {
	g.lock()
	defer g.unlock()
	g.failSequenceFollowersLocked(failed)
}

func (g *Graph) failSequenceFollowersLocked(failed *Task) {
	branch := failed.Declaration
	for c := failed.Parent; c != nil; branch, c = c.Declaration, c.Parent {
		if !c.Sequential {
			continue
		}
		if c.stoppedAfter != 0 && branch >= c.stoppedAfter {
			return
		}
		c.stoppedAfter, c.stoppedBy = branch, stoppedByTask(failed)
		g.stopFollowersLocked(c, branch)
	}
}

// stopFollowersLocked settles NotStarted every unstarted member of
// Sequence c's steps declared after branch.
func (g *Graph) stopFollowersLocked(c *Container, branch int) {
	for _, sib := range c.tasks {
		if sib.Declaration > branch {
			g.sched.followerChecks++
			g.stopUnstartedLocked(sib, c.stoppedBy)
		}
	}
	for _, child := range c.children {
		if child.Declaration > branch {
			for _, member := range appendDescendantTasks(child, nil) {
				g.sched.followerChecks++
				g.stopUnstartedLocked(member, c.stoppedBy)
			}
		}
	}
}

// stopIfFollowerLocked settles NotStarted a Task declared after a failure
// already stopped the Sequence step it belongs to: stopFollowersLocked ran
// before the Task existed, so nothing else would ever settle it.
func (g *Graph) stopIfFollowerLocked(t *Task) {
	branch := t.Declaration
	for c := t.Parent; c != nil; branch, c = c.Declaration, c.Parent {
		if c.Sequential && c.stoppedAfter != 0 && branch > c.stoppedAfter {
			g.stopUnstartedLocked(t, c.stoppedBy)
			return
		}
	}
}

// stopUnstartedLocked settles t NotStarted, stopped by by, unless it already
// started or resolved.
func (g *Graph) stopUnstartedLocked(t *Task, by *stopper) {
	if record.IsTerminalTask(t.Rec.State()) || t.sched.phase == PhaseRunning {
		return
	}
	g.markStoppedLocked(t, by)
}

// FollowerChecks counts the Sequence followers examined, so a test can prove
// repeated failures stay linear.
func (g *Graph) FollowerChecks() int {
	g.lock()
	defer g.unlock()
	return g.sched.followerChecks
}

// appendDescendantTasks appends every Task declared directly or
// transitively under c, c's own first.
func appendDescendantTasks(c *Container, out []*Task) []*Task {
	out = append(out, c.tasks...)
	for _, child := range c.children {
		out = appendDescendantTasks(child, out)
	}
	return out
}
