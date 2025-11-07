package service

import (
	"fmt"
	"io"
	"strings"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"
	exp "kpohw2/internal/infrastructure/serialization/exporter"
)

type ExportFacade struct {
	repos repository.StorageProvider
}

func NewExportFacade(p repository.StorageProvider) *ExportFacade { return &ExportFacade{repos: p} }

func (f *ExportFacade) ExportAll(format string, w io.Writer) error {
	accounts, err := f.repos.Accounts().List()
	if err != nil {
		return err
	}
	categories, err := f.repos.Categories().List()
	if err != nil {
		return err
	}
	// naive: list operations across all accounts by broad period
	// In absence of global List, derive from accounts
	var operations []*entity.Operation
	for _, a := range accounts {
		ops, err := f.repos.Operations().ListByAccount(a.ID)
		if err != nil {
			return err
		}
		operations = append(operations, ops...)
	}

	var v exp.Visitor
	ww := exp.WriterVisitor{W: w}
	switch strings.ToLower(format) {
	case "json":
		v = exp.NewJSONVisitor(ww)
	case "yaml", "yml":
		v = exp.NewYAMLVisitor(ww)
	case "csv":
		v = exp.NewCSVVisitor(ww)
	default:
		return fmt.Errorf("unknown export format: %s", format)
	}
	return v.Visit(accounts, categories, operations)
}
