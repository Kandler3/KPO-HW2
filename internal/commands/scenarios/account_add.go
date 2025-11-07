package scenarios

import (
	"fmt"
	"io"

	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/service"
)

type AccountAddCommand struct {
	Facade  *service.AccountFacade
	Factory *factory.Factory
	Name    string
	Balance int64
	Out     io.Writer
}

func (c AccountAddCommand) Execute() error {
	acc, err := c.Factory.NewBankAccount(c.Name, c.Balance)
	if err != nil {
		return err
	}
	if err := c.Facade.Create(acc); err != nil {
		return err
	}
	if c.Out != nil {
		_, _ = fmt.Fprintf(c.Out, "Создан аккаунт %s\t%s\t%d\n", acc.ID.String(), acc.Name, acc.Balance)
	}
	return nil
}
