package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/re-partners/packing-service/internal/core/domain"
)

// PackRepository implements the pack repository using PostgreSQL
type PackRepository struct {
	db *sql.DB
}

// NewPackRepository creates a new pack repository
func NewPackRepository(db *sql.DB) *PackRepository {
	return &PackRepository{db: db}
}

// GetActivePackSizes retrieves all active pack sizes
func (r *PackRepository) GetActivePackSizes(ctx context.Context) ([]int, error) {
	query := `
		SELECT size
		FROM pack_sizes
		WHERE is_active = true
		ORDER BY size DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query pack sizes: %w", err)
	}
	defer rows.Close()

	var sizes []int
	for rows.Next() {
		var size int
		if err := rows.Scan(&size); err != nil {
			return nil, fmt.Errorf("failed to scan pack size: %w", err)
		}
		sizes = append(sizes, size)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating pack sizes: %w", err)
	}

	// If no sizes in database, return default sizes
	if len(sizes) == 0 {
		return []int{250, 500, 1000, 2000, 5000}, nil
	}

	return sizes, nil
}

// GetAllPackSizes retrieves all pack sizes including inactive
func (r *PackRepository) GetAllPackSizes(ctx context.Context) ([]*domain.PackSize, error) {
	query := `
		SELECT pack_size_id, size, is_active
		FROM pack_sizes
		ORDER BY size DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query pack sizes: %w", err)
	}
	defer rows.Close()

	var sizes []*domain.PackSize
	for rows.Next() {
		size := &domain.PackSize{}
		if err := rows.Scan(&size.ID, &size.Size, &size.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan pack size: %w", err)
		}
		sizes = append(sizes, size)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating pack sizes: %w", err)
	}

	return sizes, nil
}

// AddPackSize adds a new pack size
func (r *PackRepository) AddPackSize(ctx context.Context, size int) error {
	query := `
		INSERT INTO pack_sizes (size)
		VALUES ($1)
		ON CONFLICT (size) DO UPDATE SET is_active = true
	`

	_, err := r.db.ExecContext(ctx, query, size)
	if err != nil {
		return fmt.Errorf("failed to add pack size: %w", err)
	}

	return nil
}

// DeactivatePackSize deactivates a pack size
func (r *PackRepository) DeactivatePackSize(ctx context.Context, size int) error {
	query := `
		UPDATE pack_sizes
		SET is_active = false, updated_at = CURRENT_TIMESTAMP
		WHERE size = $1
	`

	result, err := r.db.ExecContext(ctx, query, size)
	if err != nil {
		return fmt.Errorf("failed to deactivate pack size: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("pack size %d not found", size)
	}

	return nil
}

// SaveCalculation saves a packing calculation for auditing
func (r *PackRepository) SaveCalculation(ctx context.Context, calculation *domain.PackingCalculation) error {
	// Convert packs to JSON
	packsJSON, err := json.Marshal(calculation.Packs)
	if err != nil {
		return fmt.Errorf("failed to marshal packs: %w", err)
	}

	query := `
		INSERT INTO packing_calculations
		(items_ordered, calculation_result, total_packs, total_items, excess_items)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		calculation.ItemsOrdered,
		packsJSON,
		calculation.TotalPacks,
		calculation.TotalItems,
		calculation.ExcessItems,
	)

	if err != nil {
		return fmt.Errorf("failed to save calculation: %w", err)
	}

	return nil
}

// GetCalculationHistory retrieves calculation history
func (r *PackRepository) GetCalculationHistory(ctx context.Context, limit int) ([]*domain.PackingCalculation, error) {
	query := `
		SELECT items_ordered, calculation_result, total_packs, total_items, excess_items
		FROM packing_calculations
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query calculation history: %w", err)
	}
	defer rows.Close()

	var calculations []*domain.PackingCalculation
	for rows.Next() {
		calc := &domain.PackingCalculation{}
		var packsJSON []byte

		err := rows.Scan(
			&calc.ItemsOrdered,
			&packsJSON,
			&calc.TotalPacks,
			&calc.TotalItems,
			&calc.ExcessItems,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan calculation: %w", err)
		}

		// Unmarshal packs
		if err := json.Unmarshal(packsJSON, &calc.Packs); err != nil {
			return nil, fmt.Errorf("failed to unmarshal packs: %w", err)
		}

		calculations = append(calculations, calc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating calculations: %w", err)
	}

	return calculations, nil
}