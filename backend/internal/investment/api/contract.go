package api

import (
	"net/http"

	"gaas-platform/backend/internal/investment/service"

	"github.com/gin-gonic/gin"
)

// GenerateContract handles contract generation
func (h *Handler) GenerateContract(c *gin.Context) {
	var req service.GenerateContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	contract, err := h.contractService.GenerateContract(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: contract})
}

// GetContract handles contract retrieval
func (h *Handler) GetContract(c *gin.Context) {
	id := c.Param("id")

	contract, err := h.contractService.GetContract(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: contract})
}

// ListMyContracts handles my contracts listing
func (h *Handler) ListMyContracts(c *gin.Context) {
	investorID := getUserID(c)
	if investorID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	offset, limit := parsePagination(c)

	contracts, total, err := h.contractService.ListContracts(c.Request.Context(), investorID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": contracts,
			"total": total,
		},
	})
}

// ListProjectContracts handles project contracts listing
func (h *Handler) ListProjectContracts(c *gin.Context) {
	offset, limit := parsePagination(c)

	contracts, total, err := h.contractService.ListContracts(c.Request.Context(), "", offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": contracts,
			"total": total,
		},
	})
}

// SignContract handles contract signing
func (h *Handler) SignContract(c *gin.Context) {
	id := c.Param("id")

	contract, err := h.contractService.SignContractByInvestor(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: contract})
}
