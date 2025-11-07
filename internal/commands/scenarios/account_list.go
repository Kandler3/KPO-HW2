package scenarios

import (
	"fmt"
	"io"

	"kpohw2/internal/domain/service"
)

type AccountListCommand struct {
	Facade *service.AccountFacade
	Out    io.Writer
}

func (c AccountListCommand) Execute() error {
	accs, err := c.Facade.List()
	if err != nil {
		return err
	}
	for _, a := range accs {
		fmt.Fprintf(c.Out, "%s\t%s\t%d\n", a.ID.String(), a.Name, a.Balance)
	}
	return nil
}

