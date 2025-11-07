package scenarios

import (
	"fmt"
	"io"
	"time"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/service"

	"github.com/google/uuid"
)

type OperationAddCommand struct {
	Facade      *service.OperationFacade
	Factory     *factory.Factory
	AccountID   uuid.UUID
	CategoryID  uuid.UUID
	Type        entity.OperationType
	Amount      int64
	Date        time.Time
	Description string
	Out         io.Writer
}

func (c OperationAddCommand) Execute() error {
	op, err := c.Factory.NewOperation(c.Type, c.AccountID, c.Amount, c.Date, c.Description, c.CategoryID)
	if err != nil {
		return err
	}
	if err := c.Facade.Create(op); err != nil {
		return err
	}
	if c.Out != nil {
		_, _ = fmt.Fprintf(c.Out, "Создана транзакция %s\t%s\t%d\t%s\t%s\t%s\t%s\n",
			op.ID.String(), string(op.Type), op.Amount, op.Date.Format(time.RFC3339), op.Description, op.BankAccountID.String(), op.CategoryID.String())
	}
	return nil
}
