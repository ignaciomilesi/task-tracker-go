package model

import (
	"fmt"
	"slices"
)

type Documento struct {
	Codigo        string
	Emision       string
	Titulo        string
	Tipo          string
	UbicacionPath *string
	BackupPath    *string
}

var tiposDocumentoValidos = []string{"plano", "et", "dtc", "informe"}

func (d Documento) Validar() error {
	if !slices.Contains(tiposDocumentoValidos, d.Tipo) {
		return fmt.Errorf("%w: el tipo no es válido. Los tipos de documento válidos son: %q", ErrParametrosNoValidos, tiposDocumentoValidos)
	}
	return nil
}
