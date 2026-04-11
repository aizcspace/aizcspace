package api

import (
	"net/http"

	"gaas-platform/backend/internal/investment/service"

	"github.com/gin-gonic/gin"
)

// Invest handles investment creation
func (h *Handler) Invest(c *gin.Context) {
	investorID := getUserID(c)
	if investorID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	var req service.InvestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	investment, err := h.investmentService.Invest(c.Request.Context(), investorID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: investment})
}

// GetInvestment handles investment retrieval
func (h *Handler) GetInvestment(c *gin.Context) {
	id := c.Param("id")

	investment, err := h.investmentService.GetInvestment(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: investment})
}

// ListProjectInvestments handles project investments listing
func (h *Handler) ListProjectInvestments(c *gin.Context) {
	id := c.Param("id")
	offset, limit := parsePagination(c)

	investments, total, err := h.investmentService.ListProjectInvestments(c.Request.Context(), id, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": investments,
			"total": total,
		},
	})
}

// ExitInvestment handles investment exit
func (h *Handler) ExitInvestment(c *gin.Context) {
	id := c.Param("id")

	var req service.ExitInvestmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	investment, err := h.investmentService.ExitInvestment(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: investment})
}

// GetPortfolio handles portfolio retrieval
func (h *Handler) GetPortfolio(c *gin.Context) {
	investorID := getUserID(c)
	if investorID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	portfolio, err := h.investmentService.GetPortfolio(c.Request.Context(), investorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: portfolio})
}

// GetPortfolioSummary handles portfolio summary
func (h *Handler) GetPortfolioSummary(c *gin.Context) {
	investorID := getUserID(c)
	if investorID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	summary, err := h.investmentService.GetPortfolioSummary(c.Request.Context(), investorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: summary})
}

// GetInvestorStats handles investor stats
func (h *Handler) GetInvestorStats(c *gin.Context) {
	investorID := getUserID(c)
	if investorID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	stats, err := h.investmentService.GetInvestorStats(c.Request.Context(), investorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: stats})
}

// CreateDividend handles dividend creation
func (h *Handler) CreateDividend(c *gin.Context) {
	var req service.CreateDividendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	dividend, err := h.dividendService.CreateDividend(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: dividend})
}

// CalculateDividend handles dividend calculation
func (h *Handler) CalculateDividend(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Period   string `json:"period" binding:"required"`
		Revenue  int64  `json:"revenue" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	dividend, err := h.dividendService.CalculateDividend(c.Request.Context(), id, req.Period, req.Revenue)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: dividend})
}

// ListDividends handles dividend listing
func (h *Handler) ListDividends(c *gin.Context) {
	id := c.Param("id")
	offset, limit := parsePagination(c)

	dividends, total, err := h.dividendService.ListDividends(c.Request.Context(), id, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": dividends,
			"total": total,
		},
	})
}

// GetDividend handles dividend retrieval
func (h *Handler) GetDividend(c *gin.Context) {
	id := c.Param("id")

	dividend, err := h.dividendService.GetDividend(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: dividend})
}

// DistributeDividend handles dividend distribution
func (h *Handler) DistributeDividend(c *gin.Context) {
	id := c.Param("id")

	if err := h.dividendService.DistributeDividend(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "dividend distributed"})
}

// ListDividendDistributions handles dividend distribution listing
func (h *Handler) ListDividendDistributions(c *gin.Context) {
	id := c.Param("id")

	distributions, err := h.dividendService.ListDividendDistributions(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: distributions})
}

// GetMyDividends handles my dividends listing
func (h *Handler) GetMyDividends(c *gin.Context) {
	investorID := getUserID(c)
	if investorID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	offset, limit := parsePagination(c)

	dividends, total, err := h.dividendService.GetInvestorDividends(c.Request.Context(), investorID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": dividends,
			"total": total,
		},
	})
}
