package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	cmdList map[string]func(s *state, cmd command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.cmdList[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command %s", cmd.name)
	}
	err := handler(s, cmd)
	return err
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	if name == "" {
		return
	}
	c.cmdList[name] = f
}
