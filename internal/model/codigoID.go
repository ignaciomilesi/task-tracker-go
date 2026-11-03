package model

import (
	"fmt"
	"strconv"
	"time"
)

type CodigoID struct {
	Codigo             string
	Descripcion        *string
	Estado             string
	FechaPedido        time.Time
	FechaActualizacion *time.Time
}

func (c CodigoID) Validar() error {
	if len(c.Codigo) > 8 {
		return fmt.Errorf("%w: el códigoID no posee el largo esperado", ErrParametrosNoValidos)
	}

	if _, err := strconv.Atoi(c.Codigo); err != nil {
		return fmt.Errorf("%w: no es un código válido", ErrParametrosNoValidos)
	}

	return nil
}
