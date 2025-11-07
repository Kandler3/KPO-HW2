package exporter

import (
	"encoding/csv"
	"strconv"
	"time"

	"kpohw2/internal/domain/entity"
)

type CSVVisitor struct{ WriterVisitor }

func NewCSVVisitor(w WriterVisitor) *CSVVisitor { return &CSVVisitor{WriterVisitor: w} }

// CSV schema mirrors importer: header kind,id,name,type,balance,bank_account_id,amount,date,description,category_id
func (v *CSVVisitor) Visit(accounts []*entity.BankAccount, categories []*entity.Category, operations []*entity.Operation) error {
	w := csv.NewWriter(v.W)
	if err := w.Write([]string{"kind", "id", "name", "type", "balance", "bank_account_id", "amount", "date", "description", "category_id"}); err != nil {
		return err
	}
	for _, a := range accounts {
		if err := w.Write([]string{"account", a.ID.String(), a.Name, "", intToStr(a.Balance), "", "", "", "", ""}); err != nil {
			return err
		}
	}
	for _, c := range categories {
		if err := w.Write([]string{"category", c.ID.String(), c.Name, string(c.Type), "", "", "", "", "", ""}); err != nil {
			return err
		}
	}
	for _, o := range operations {
		if err := w.Write([]string{"operation", o.ID.String(), "", string(o.Type), "", o.BankAccountID.String(), intToStr(o.Amount), o.Date.Format(time.RFC3339), o.Description, o.CategoryID.String()}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func intToStr(v int64) string { return strconv.FormatInt(v, 10) }
