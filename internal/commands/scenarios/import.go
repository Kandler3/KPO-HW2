package scenarios

import (
	"io"

	"kpohw2/internal/domain/service"
)

type ImportCommand struct {
	Facade *service.ImportFacade
	Format string
	In     io.Reader
}

func (c ImportCommand) Execute() error { return c.Facade.ImportAll(c.Format, c.In) }
