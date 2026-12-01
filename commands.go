package main

import "fmt"

type command struct {
	name      string
	arguments []string
}

type commands struct {
	registry map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	function, ok := c.registry[cmd.name]
	if !ok {
		return fmt.Errorf("cannot access the function from the command registry")
	}

	err := function(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registry[name] = f
}
