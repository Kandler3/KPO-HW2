package service

import (
	"fmt"
	"io"
	"strings"

	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/repository"
	imp "kpohw2/internal/infrastructure/serialization/importer"
)

type ImportFacade struct {
	fac   *factory.Factory
	repos repository.StorageProvider
}

func NewImportFacade(f *factory.Factory, p repository.StorageProvider) *ImportFacade {
	return &ImportFacade{fac: f, repos: p}
}

func (f *ImportFacade) ImportAll(format string, r io.Reader) error {
	var importer imp.Importer
	switch strings.ToLower(format) {
	case "json":
		importer = imp.NewJSONImporter()
	case "yaml", "yml":
		importer = imp.NewYAMLImporter()
	case "csv":
		importer = imp.NewCSVImporter()
	default:
		return fmt.Errorf("unknown import format: %s", format)
	}
	return importer.ImportAll(r, f.fac, f.repos)
}
