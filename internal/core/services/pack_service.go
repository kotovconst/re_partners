package services

import (
	"context"
	"fmt"

	"github.com/re-partners/packing-service/internal/core/domain"
	"github.com/re-partners/packing-service/internal/core/ports"
)

// PackService implements the packing business logic
type PackService struct {
	packRepo       ports.PackRepository
	packingService *domain.PackingService
}

// NewPackService creates a new pack service
func NewPackService(packRepo ports.PackRepository) *PackService {
	return &PackService{
		packRepo: packRepo,
	}
}

// GetAvailablePackSizes retrieves all available pack sizes
func (s *PackService) GetAvailablePackSizes(ctx context.Context) ([]int, error) {
	sizes, err := s.packRepo.GetActivePackSizes(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get pack sizes: %w", err)
	}

	// Initialize packing service with current sizes
	s.packingService = domain.NewPackingService(sizes)

	return sizes, nil
}

// CalculatePacks calculates the optimal packs for the given number of items
func (s *PackService) CalculatePacks(ctx context.Context, itemsOrdered int) (*domain.PackingCalculation, error) {
	// Get current pack sizes if not already loaded
	if s.packingService == nil {
		sizes, err := s.packRepo.GetActivePackSizes(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get pack sizes: %w", err)
		}
		s.packingService = domain.NewPackingService(sizes)
	}

	// Calculate optimal packing
	calculation, err := s.packingService.CalculatePacks(itemsOrdered)
	if err != nil {
		return nil, err
	}

	// Store calculation in database for auditing
	if err := s.packRepo.SaveCalculation(ctx, calculation); err != nil {
		// Log error but don't fail the calculation
		fmt.Printf("Failed to save calculation: %v\n", err)
	}

	return calculation, nil
}

// AddPackSize adds a new pack size
func (s *PackService) AddPackSize(ctx context.Context, size int) error {
	if err := domain.ValidatePackSize(size); err != nil {
		return err
	}

	return s.packRepo.AddPackSize(ctx, size)
}

// RemovePackSize deactivates a pack size
func (s *PackService) RemovePackSize(ctx context.Context, size int) error {
	return s.packRepo.DeactivatePackSize(ctx, size)
}