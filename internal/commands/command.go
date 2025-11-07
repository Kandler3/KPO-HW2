package commands

// Command represents a user scenario.
type Command interface {
	Execute() error
}

