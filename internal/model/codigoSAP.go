package model

import (
	"fmt"
	"strconv"
)

type CodigoSAP struct {
	Codigo      string
	Descripcion *string
}

func (c CodigoSAP) Validar() error {
	if len(c.Codigo) != 10 {
		return fmt.Errorf("%w: el códigoSAP no posee el largo esperado", ErrParametrosNoValidos)
	}

	if _, err := strconv.Atoi(c.Codigo); err != nil {
		return fmt.Errorf("%w: no es un código válido", ErrParametrosNoValidos)
	}

	return nil
}
