package exporter

import (
	"gopkg.in/yaml.v3"

	"kpohw2/internal/domain/entity"
)

type YAMLVisitor struct{ WriterVisitor }

func NewYAMLVisitor(w WriterVisitor) *YAMLVisitor { return &YAMLVisitor{WriterVisitor: w} }

func (v *YAMLVisitor) Visit(accounts []*entity.BankAccount, categories []*entity.Category, operations []*entity.Operation) error {
	dump := toDump(accounts, categories, operations)
	enc := yaml.NewEncoder(v.W)
	defer enc.Close()
	return enc.Encode(dump)
}
