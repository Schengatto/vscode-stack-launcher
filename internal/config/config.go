package config

import "strings"

type Stack struct {
	ID         string
	Name       string
	Profile    string
	Extensions []string
}

func (s *Stack) HasDedicatedProfile() bool {
	return s.Profile != ""
}

type Config struct {
	Source           string
	CodeCommand      string
	CommonExtensions []string
	Stacks           []*Stack
}

func newConfig(source string) *Config {
	defaultStack := &Stack{ID: "default", Name: "Default (standard profile)"}
	return &Config{Source: source, Stacks: []*Stack{defaultStack}}
}

func (c *Config) FindStack(id string) *Stack {
	for _, stack := range c.Stacks {
		if strings.EqualFold(stack.ID, id) {
			return stack
		}
	}
	return nil
}

func (c *Config) findOrAddStack(id string) *Stack {
	if stack := c.FindStack(id); stack != nil {
		return stack
	}
	stack := &Stack{ID: id, Name: id, Profile: id}
	c.Stacks = append(c.Stacks, stack)
	return stack
}
