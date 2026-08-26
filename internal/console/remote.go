package console

import "github.com/myfei57/zxy-77/internal/crane"

func (cs *Console) ApplyCab(c *crane.Crane, cmd crane.Command) crane.Command {
	merged := c.ApplyCab(cmd)
	cs.Audit.Record(c.ID, "cab-command", cmd.Action)
	return merged
}

func (cs *Console) ApplyRemote(c *crane.Crane, cmd crane.Command) crane.Command {
	merged := c.ApplyRemote(cmd)
	cs.Audit.Record(c.ID, "remote-command", cmd.Action)
	return merged
}

func (cs *Console) ResetCommand(c *crane.Crane) {
	c.ClearStop()
	cs.Audit.Record(c.ID, "command-reset", "stops cleared")
}

func (cs *Console) ExecuteLast(c *crane.Crane) error {
	return c.Execute(cs.Slew, cs.Trolley, cs.Hoist, cs.Audit)
}
