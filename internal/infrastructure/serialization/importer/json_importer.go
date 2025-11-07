package importer

import (
	"encoding/json"
	"io"

	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/repository"
)

type JSONImporter struct{ baseImporter }

func NewJSONImporter() *JSONImporter { return &JSONImporter{} }

func (j *JSONImporter) ImportAll(r io.Reader, fac *factory.Factory, store repository.StorageProvider) error {
	return j.run(r, fac, store, j.parse)
}

func (j *JSONImporter) parse(r io.Reader) (DataDump, error) {
	dec := json.NewDecoder(r)
	var d DataDump
	if err := dec.Decode(&d); err != nil {
		return DataDump{}, err
	}
	return d, nil
}
