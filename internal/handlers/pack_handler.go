package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/re-partners/packing-service/internal/core/domain"
	"github.com/re-partners/packing-service/internal/core/ports"
)

// PackHandler handles HTTP requests for packing service
type PackHandler struct {
	packService ports.PackService
}

// NewPackHandler creates a new pack handler
func NewPackHandler(packService ports.PackService) *PackHandler {
	return &PackHandler{
		packService: packService,
	}
}

// PackSizesResponse represents the response for pack sizes endpoint
type PackSizesResponse struct {
	PackSizes []int `json:"pack_sizes"`
}

// CalculatePacksRequest represents the request for pack calculation
type CalculatePacksRequest struct {
	ItemsOrdered int `json:"items_ordered" binding:"required,min=1"`
}

// CalculatePacksResponse represents the response for pack calculation
type CalculatePacksResponse struct {
	ItemsOrdered int                  `json:"items_ordered"`
	Packs        []domain.PackResult  `json:"packs"`
	Summary      PackingSummary       `json:"summary"`
}

// PackingSummary provides a summary of the packing calculation
type PackingSummary struct {
	TotalPacks  int    `json:"total_packs"`
	TotalItems  int    `json:"total_items"`
	ExcessItems int    `json:"excess_items"`
	PacksString string `json:"packs_string"` // Human-readable format like "2 x 5000, 1 x 250"
}

// GetPackSizes godoc
// @Summary Get all available pack sizes
// @Description Returns a list of all available pack sizes
// @Tags packs
// @Produce json
// @Success 200 {object} PackSizesResponse
// @Router /api/v1/packs/sizes [get]
func (h *PackHandler) GetPackSizes(c *gin.Context) {
	sizes, err := h.packService.GetAvailablePackSizes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve pack sizes",
		})
		return
	}

	c.JSON(http.StatusOK, PackSizesResponse{
		PackSizes: sizes,
	})
}

// CalculatePacks godoc
// @Summary Calculate optimal packs for given items
// @Description Calculates the optimal combination of packs for the specified number of items
// @Tags packs
// @Accept json
// @Produce json
// @Param request body CalculatePacksRequest true "Calculate packs request"
// @Success 200 {object} CalculatePacksResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/packs/calculate [post]
func (h *PackHandler) CalculatePacks(c *gin.Context) {
	var req CalculatePacksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	calculation, err := h.packService.CalculatePacks(c.Request.Context(), req.ItemsOrdered)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := CalculatePacksResponse{
		ItemsOrdered: calculation.ItemsOrdered,
		Packs:        calculation.Packs,
		Summary: PackingSummary{
			TotalPacks:  calculation.TotalPacks,
			TotalItems:  calculation.TotalItems,
			ExcessItems: calculation.ExcessItems,
			PacksString: domain.FormatPacksDisplay(calculation.Packs),
		},
	}

	c.JSON(http.StatusOK, response)
}

// CalculatePacksFromURL godoc
// @Summary Calculate optimal packs from URL parameter
// @Description Calculates the optimal combination of packs for the specified number of items
// @Tags packs
// @Produce json
// @Param items path int true "Number of items to pack"
// @Success 200 {object} CalculatePacksResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/packs/calculate/{items} [get]
func (h *PackHandler) CalculatePacksFromURL(c *gin.Context) {
	itemsStr := c.Param("items")
	items, err := strconv.Atoi(itemsStr)
	if err != nil || items <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid number of items",
		})
		return
	}

	calculation, err := h.packService.CalculatePacks(c.Request.Context(), items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := CalculatePacksResponse{
		ItemsOrdered: calculation.ItemsOrdered,
		Packs:        calculation.Packs,
		Summary: PackingSummary{
			TotalPacks:  calculation.TotalPacks,
			TotalItems:  calculation.TotalItems,
			ExcessItems: calculation.ExcessItems,
			PacksString: domain.FormatPacksDisplay(calculation.Packs),
		},
	}

	c.JSON(http.StatusOK, response)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}