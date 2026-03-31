package ports

import (
	"context"

	"github.com/re-partners/packing-service/internal/core/domain"
)

// PackService defines the interface for pack business logic
type PackService interface {
	// GetAvailablePackSizes retrieves all available pack sizes
	GetAvailablePackSizes(ctx context.Context) ([]int, error)

	// CalculatePacks calculates optimal packs for given items
	CalculatePacks(ctx context.Context, itemsOrdered int) (*domain.PackingCalculation, error)

	// AddPackSize adds a new pack size
	AddPackSize(ctx context.Context, size int) error

	// RemovePackSize deactivates a pack size
	RemovePackSize(ctx context.Context, size int) error
}

// PackRepository defines the interface for pack data access
type PackRepository interface {
	// GetActivePackSizes retrieves all active pack sizes
	GetActivePackSizes(ctx context.Context) ([]int, error)

	// GetAllPackSizes retrieves all pack sizes including inactive
	GetAllPackSizes(ctx context.Context) ([]*domain.PackSize, error)

	// AddPackSize adds a new pack size
	AddPackSize(ctx context.Context, size int) error

	// DeactivatePackSize deactivates a pack size
	DeactivatePackSize(ctx context.Context, size int) error

	// SaveCalculation saves a packing calculation for auditing
	SaveCalculation(ctx context.Context, calculation *domain.PackingCalculation) error

	// GetCalculationHistory retrieves calculation history
	GetCalculationHistory(ctx context.Context, limit int) ([]*domain.PackingCalculation, error)
}