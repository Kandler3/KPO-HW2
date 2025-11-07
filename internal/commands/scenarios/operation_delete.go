package scenarios

import (
	"kpohw2/internal/domain/service"

	"github.com/google/uuid"
)

type OperationDeleteCommand struct {
	Facade *service.OperationFacade
	ID     uuid.UUID
}

func (c OperationDeleteCommand) Execute() error { return c.Facade.Delete(c.ID) }

