package exporter

import (
	"encoding/json"

	"kpohw2/internal/domain/entity"
)

type JSONVisitor struct{ WriterVisitor }

func NewJSONVisitor(w WriterVisitor) *JSONVisitor { return &JSONVisitor{WriterVisitor: w} }

func (v *JSONVisitor) Visit(accounts []*entity.BankAccount, categories []*entity.Category, operations []*entity.Operation) error {
	dump := toDump(accounts, categories, operations)
	enc := json.NewEncoder(v.W)
	enc.SetIndent("", "  ")
	return enc.Encode(dump)
}
