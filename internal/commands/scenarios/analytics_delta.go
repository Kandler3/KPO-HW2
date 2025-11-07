package scenarios

import (
	"fmt"
	"io"
	"time"

	"kpohw2/internal/domain/service"
)

type AnalyticsDeltaCommand struct {
	Facade *service.AnalyticsFacade
	From   time.Time
	To     time.Time
	Out    io.Writer
}

func (c AnalyticsDeltaCommand) Execute() error {
	d, err := c.Facade.BalanceDelta(c.From, c.To)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.Out, "%d\n", d)
	return err
}

