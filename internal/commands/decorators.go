package commands

import (
	"fmt"
	"io"
	"time"
)

type timedCommand struct {
	name string
	out  io.Writer
	next Command
}

func (t timedCommand) Execute() error {
	start := time.Now()
	err := t.next.Execute()
	dur := time.Since(start)
	if t.out != nil {
		fmt.Fprintf(t.out, "command %s took %s\n", t.name, dur)
	}
	return err
}

// WithTiming decorates a command to measure execution time and write to out.
func WithTiming(name string, out io.Writer, c Command) Command {
	return timedCommand{name: name, out: out, next: c}
}

