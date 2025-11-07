package importer

import (
	"io"

	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/repository"

	"gopkg.in/yaml.v3"
)

type YAMLImporter struct{ baseImporter }

func NewYAMLImporter() *YAMLImporter { return &YAMLImporter{} }

func (y *YAMLImporter) ImportAll(r io.Reader, fac *factory.Factory, store repository.StorageProvider) error {
	return y.run(r, fac, store, y.parse)
}

func (y *YAMLImporter) parse(r io.Reader) (DataDump, error) {
	dec := yaml.NewDecoder(r)
	var d DataDump
	if err := dec.Decode(&d); err != nil {
		return DataDump{}, err
	}
	return d, nil
}
