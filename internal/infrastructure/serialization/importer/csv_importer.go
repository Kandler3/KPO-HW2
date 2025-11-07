package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/repository"
)

// CSV format: header with columns: kind,id,name,type,balance,bank_account_id,amount,date,description,category_id
// Each row's fields depend on kind: account|category|operation
type CSVImporter struct{ baseImporter }

func NewCSVImporter() *CSVImporter { return &CSVImporter{} }

func (c *CSVImporter) ImportAll(r io.Reader, fac *factory.Factory, store repository.StorageProvider) error {
	return c.run(r, fac, store, c.parse)
}

// NOTE: To keep template method intact, we implement parse and reuse baseImporter.run
func (c *CSVImporter) parse(r io.Reader) (DataDump, error) {
	rd := csv.NewReader(r)
	rd.TrimLeadingSpace = true
	rows, err := rd.ReadAll()
	if err != nil {
		return DataDump{}, err
	}
	if len(rows) == 0 {
		return DataDump{}, nil
	}
	header := rows[0]
	idx := func(name string) int {
		for i, h := range header {
			if h == name {
				return i
			}
		}
		return -1
	}
	kKind := idx("kind")
	if kKind == -1 {
		return DataDump{}, fmt.Errorf("csv: missing kind column")
	}

	kID := idx("id")
	kName := idx("name")
	kType := idx("type")
	kBalance := idx("balance")
	kAccount := idx("bank_account_id")
	kAmount := idx("amount")
	kDate := idx("date")
	kDesc := idx("description")
	kCat := idx("category_id")

	var dump DataDump
	for _, row := range rows[1:] {
		kind := row[kKind]
		switch kind {
		case "account":
			var bal int64
			if kBalance >= 0 && kBalance < len(row) && row[kBalance] != "" {
				v, err := strconv.ParseInt(row[kBalance], 10, 64)
				if err != nil {
					return DataDump{}, err
				}
				bal = v
			}
			dump.Accounts = append(dump.Accounts, AccountDTO{
				ID:      getField(row, kID),
				Name:    getField(row, kName),
				Balance: bal,
			})
		case "category":
			dump.Categories = append(dump.Categories, CategoryDTO{
				ID:   getField(row, kID),
				Type: entity.CategoryType(getField(row, kType)),
				Name: getField(row, kName),
			})
		case "operation":
			var amount int64
			if kAmount >= 0 && kAmount < len(row) && row[kAmount] != "" {
				v, err := strconv.ParseInt(row[kAmount], 10, 64)
				if err != nil {
					return DataDump{}, err
				}
				amount = v
			}
			dump.Operations = append(dump.Operations, OperationDTO{
				ID:            getField(row, kID),
				Type:          entity.OperationType(getField(row, kType)),
				BankAccountID: getField(row, kAccount),
				Amount:        amount,
				Date:          getField(row, kDate),
				Description:   getField(row, kDesc),
				CategoryID:    getField(row, kCat),
			})
		default:
			return DataDump{}, fmt.Errorf("csv: unknown kind %q", kind)
		}
	}
	return dump, nil
}

func getField(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return row[i]
}
