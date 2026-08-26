package crane

import (
	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/trolley"
)

func (c *Crane) Merge(in Command) Command {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Sequence++
	sequence := c.Sequence
	switch {
	case in.Action == ActionStop:
		if in.Source == SourceCab {
			c.CabStop = true
		} else {
			c.RemoteStop = true
		}
		c.StopSequence = sequence
		c.Last = in
		return in
	case c.CabStop || c.RemoteStop:
		c.BlockedMoves = append(c.BlockedMoves, in.Action)
		return c.Last
	default:
		c.Last = in
		return in
	}
}

func (c *Crane) ApplyCab(cmd Command) Command {
	return c.Merge(cmd)
}

func (c *Crane) ApplyRemote(cmd Command) Command {
	return c.Merge(cmd)
}

func (c *Crane) LastCommand() Command {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Last
}

func (c *Crane) StopsPending() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.CabStop || c.RemoteStop
}

func (c *Crane) ClearStop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.CabStop = false
	c.RemoteStop = false
}

func (c *Crane) CommandSequence() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Sequence
}

func (c *Crane) StopSequenceNow() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.StopSequence
}

func (c *Crane) BlockedMovesNow() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.BlockedMoves...)
}

func (c *Crane) Execute(sl *slew.Slew, tr *trolley.Trolley, h *hoist.Hoist, recorder *audit.Audit) error {
	last := c.LastCommand()
	switch last.Action {
	case ActionStop:
		switch last.Axis {
		case "trolley":
			return trolley.Stop(tr, recorder)
		case "hoist":
			return hoist.Stop(h, recorder)
		default:
			return slew.Stop(sl, recorder)
		}
	case ActionSwing:
		return slew.Swing(sl, last.Angle, recorder)
	case ActionTrolley:
		return trolley.Move(tr, h)
	case ActionRaise:
		return hoist.Raise(h, recorder)
	case ActionLower:
		return hoist.Lower(h)
	}
	return nil
}
