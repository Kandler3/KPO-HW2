package scenarios

import (
	"io"

	"kpohw2/internal/domain/service"
)

type ExportCommand struct {
	Facade *service.ExportFacade
	Format string
	Out    io.Writer
}

func (c ExportCommand) Execute() error { return c.Facade.ExportAll(c.Format, c.Out) }

