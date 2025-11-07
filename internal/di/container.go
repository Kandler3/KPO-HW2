package di

import (
	"fmt"

	"go.uber.org/dig"

	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/repository"
	"kpohw2/internal/domain/service"
	mem "kpohw2/internal/infrastructure/memory"
	prox "kpohw2/internal/infrastructure/proxy"
	sqlp "kpohw2/internal/infrastructure/sqlite"
)

type Options struct {
	Storage string // memory | sqlite-proxy
	DBPath  string // used when Storage == sqlite-proxy
}

// BuildContainer assembles DI container with storage and facades.
func BuildContainer(opts Options) (*dig.Container, error) {
	c := dig.New()

	// Provide options
	if err := c.Provide(func() Options { return opts }); err != nil {
		return nil, err
	}

	// Provide storage provider based on opts.Storage
	if err := c.Provide(func(o Options) (repository.StorageProvider, error) {
		switch o.Storage {
		case "memory":
			return mem.NewMemoryProvider(), nil
		case "sqlite-proxy":
			base, err := sqlp.NewSQLiteProvider(o.DBPath)
			if err != nil {
				return nil, err
			}
			return prox.NewCachedProvider(base)
		default:
			return nil, fmt.Errorf("unknown storage: %s", o.Storage)
		}
	}); err != nil {
		return nil, err
	}

	// Provide factory
	if err := c.Provide(factory.New); err != nil {
		return nil, err
	}

	// Provide facades
	if err := c.Provide(service.NewAccountFacade); err != nil {
		return nil, err
	}
	if err := c.Provide(service.NewCategoryFacade); err != nil {
		return nil, err
	}
	if err := c.Provide(service.NewOperationFacade); err != nil {
		return nil, err
	}
	if err := c.Provide(service.NewAnalyticsFacade); err != nil {
		return nil, err
	}
	if err := c.Provide(service.NewExportFacade); err != nil {
		return nil, err
	}
	if err := c.Provide(service.NewImportFacade); err != nil {
		return nil, err
	}

	return c, nil
}

