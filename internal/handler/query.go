package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func parseIntQuery(c *gin.Context, name string, defaultValue int) (int, error) {
	value, exists := c.GetQuery(name)
	if !exists {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parámetro '%s' inválido: %w", name, err)
	}
	return parsed, nil
}

func parseBoolQuery(c *gin.Context, name string, defaultValue bool) (bool, error) {
	value, exists := c.GetQuery(name)
	if !exists {
		return defaultValue, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("parámetro '%s' inválido: %w", name, err)
	}
	return parsed, nil
}

func respondInvalidQuery(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error":   "Parámetros de consulta no válidos",
		"detalle": err.Error(),
	})
}
