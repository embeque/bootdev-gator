package main

type command struct {
	name      string
	arguments []string
}

type commands struct {
	registry map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.registry[cmd.name](s, cmd)
	// if err!=nil {
	// 	return err
	// }
	return err
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registry[name] = f
}
