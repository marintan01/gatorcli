package main

import (
	"fmt"
)

type command struct {
	Name      string
	arguments []string
}

type commands struct {
	commandMap map[string]func(*state, command) error
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commandMap[name] = f
}

func (c *commands) run(s *state, cmd command) error {
	function, ok := c.commandMap[cmd.Name]
	if !ok {
		return fmt.Errorf("comando non trovato eseguibile")
	}

	return function(s, cmd)
}
