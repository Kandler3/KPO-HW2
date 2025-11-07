package scenarios

import (
	"fmt"
	"io"
	"time"

	"kpohw2/internal/domain/service"

	"github.com/google/uuid"
)

type OperationListByAccountCommand struct {
	Facade    *service.OperationFacade
	AccountID uuid.UUID
	Out       io.Writer
}

func (c OperationListByAccountCommand) Execute() error {
	ops, err := c.Facade.ListByAccount(c.AccountID)
	if err != nil {
		return err
	}
	for _, o := range ops {
		// ID  TYPE  AMOUNT  DATE  DESC  CATEGORY
		fmt.Fprintf(c.Out, "%s\t%s\t%d\t%s\t%s\t%s\n",
			o.ID.String(), string(o.Type), o.Amount, o.Date.Format(time.RFC3339), o.Description, o.CategoryID.String(),
		)
	}
	return nil
}

