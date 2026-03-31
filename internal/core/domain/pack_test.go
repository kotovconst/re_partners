package domain_test

import (
	"testing"

	"github.com/re-partners/packing-service/internal/core/domain"
	"github.com/stretchr/testify/assert"
)

func TestPackingService_CalculatePacks(t *testing.T) {
	// Standard pack sizes as per requirements
	standardSizes := []int{250, 500, 1000, 2000, 5000}
	service := domain.NewPackingService(standardSizes)

	tests := []struct {
		name             string
		itemsOrdered     int
		expectedPacks    []domain.PackResult
		expectedTotal    int
		expectedExcess   int
		acceptableAlts   [][]domain.PackResult // Alternative acceptable solutions
	}{
		{
			name:         "1 item",
			itemsOrdered: 1,
			expectedPacks: []domain.PackResult{
				{Size: 250, Quantity: 1},
			},
			expectedTotal:  250,
			expectedExcess: 249,
		},
		{
			name:         "250 items - exact match",
			itemsOrdered: 250,
			expectedPacks: []domain.PackResult{
				{Size: 250, Quantity: 1},
			},
			expectedTotal:  250,
			expectedExcess: 0,
		},
		{
			name:         "251 items",
			itemsOrdered: 251,
			expectedPacks: []domain.PackResult{
				{Size: 500, Quantity: 1},
			},
			expectedTotal:  500,
			expectedExcess: 249,
		},
		{
			name:         "501 items",
			itemsOrdered: 501,
			expectedPacks: []domain.PackResult{
				{Size: 500, Quantity: 1},
				{Size: 250, Quantity: 1},
			},
			expectedTotal:  750,
			expectedExcess: 249,
		},
		{
			name:         "750 items - exact with multiple packs",
			itemsOrdered: 750,
			expectedPacks: []domain.PackResult{
				{Size: 500, Quantity: 1},
				{Size: 250, Quantity: 1},
			},
			expectedTotal:  750,
			expectedExcess: 0,
		},
		{
			name:         "12001 items",
			itemsOrdered: 12001,
			expectedPacks: []domain.PackResult{
				{Size: 5000, Quantity: 2},
				{Size: 2000, Quantity: 1},
				{Size: 250, Quantity: 1},
			},
			expectedTotal:  12250,
			expectedExcess: 249,
		},
		{
			name:         "12261 items - requires 2x250 packs",
			itemsOrdered: 12261,
			expectedPacks: []domain.PackResult{
				{Size: 5000, Quantity: 2},
				{Size: 2000, Quantity: 1},
				{Size: 250, Quantity: 2},
			},
			expectedTotal:  12500,
			expectedExcess: 239,
		},
		{
			name:         "5000 items - exact match single pack",
			itemsOrdered: 5000,
			expectedPacks: []domain.PackResult{
				{Size: 5000, Quantity: 1},
			},
			expectedTotal:  5000,
			expectedExcess: 0,
		},
		{
			name:         "7500 items - exact match multiple sizes",
			itemsOrdered: 7500,
			expectedPacks: []domain.PackResult{
				{Size: 5000, Quantity: 1},
				{Size: 2000, Quantity: 1},
				{Size: 500, Quantity: 1},
			},
			expectedTotal:  7500,
			expectedExcess: 0,
		},
		{
			name:         "499 items",
			itemsOrdered: 499,
			expectedPacks: []domain.PackResult{
				{Size: 500, Quantity: 1},
			},
			expectedTotal:  500,
			expectedExcess: 1,
		},
		{
			name:         "1001 items",
			itemsOrdered: 1001,
			expectedPacks: []domain.PackResult{
				{Size: 1000, Quantity: 1},
				{Size: 250, Quantity: 1},
			},
			expectedTotal:  1250,
			expectedExcess: 249,
			acceptableAlts: [][]domain.PackResult{
				{
					{Size: 2000, Quantity: 1},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.CalculatePacks(tt.itemsOrdered)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.itemsOrdered, result.ItemsOrdered)
			assert.Equal(t, tt.expectedTotal, result.TotalItems)
			assert.Equal(t, tt.expectedExcess, result.ExcessItems)

			// Check if the result matches expected or acceptable alternatives
			if !packsEqual(result.Packs, tt.expectedPacks) {
				found := false
				for _, alt := range tt.acceptableAlts {
					if packsEqual(result.Packs, alt) {
						found = true
						break
					}
				}
				if !found {
					assert.Equal(t, tt.expectedPacks, result.Packs, "Packs don't match expected or alternatives")
				}
			}

			// Verify the solution is valid
			assert.GreaterOrEqual(t, result.TotalItems, tt.itemsOrdered, "Total items should cover ordered items")
		})
	}
}

func TestPackingService_InvalidInputs(t *testing.T) {
	standardSizes := []int{250, 500, 1000, 2000, 5000}
	service := domain.NewPackingService(standardSizes)

	tests := []struct {
		name         string
		itemsOrdered int
		expectError  bool
	}{
		{
			name:         "Zero items",
			itemsOrdered: 0,
			expectError:  true,
		},
		{
			name:         "Negative items",
			itemsOrdered: -100,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.CalculatePacks(tt.itemsOrdered)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestPackingService_EmptySizes(t *testing.T) {
	service := domain.NewPackingService([]int{})

	result, err := service.CalculatePacks(100)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "no pack sizes available")
}

func TestPackingService_SingleSize(t *testing.T) {
	service := domain.NewPackingService([]int{100})

	tests := []struct {
		name           string
		itemsOrdered   int
		expectedPacks  []domain.PackResult
		expectedTotal  int
		expectedExcess int
	}{
		{
			name:         "Exact match",
			itemsOrdered: 100,
			expectedPacks: []domain.PackResult{
				{Size: 100, Quantity: 1},
			},
			expectedTotal:  100,
			expectedExcess: 0,
		},
		{
			name:         "Multiple packs needed",
			itemsOrdered: 250,
			expectedPacks: []domain.PackResult{
				{Size: 100, Quantity: 3},
			},
			expectedTotal:  300,
			expectedExcess: 50,
		},
		{
			name:         "Less than pack size",
			itemsOrdered: 50,
			expectedPacks: []domain.PackResult{
				{Size: 100, Quantity: 1},
			},
			expectedTotal:  100,
			expectedExcess: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.CalculatePacks(tt.itemsOrdered)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expectedPacks, result.Packs)
			assert.Equal(t, tt.expectedTotal, result.TotalItems)
			assert.Equal(t, tt.expectedExcess, result.ExcessItems)
		})
	}
}

func TestFormatPacksDisplay(t *testing.T) {
	tests := []struct {
		name     string
		packs    []domain.PackResult
		expected string
	}{
		{
			name:     "Empty packs",
			packs:    []domain.PackResult{},
			expected: "No packs",
		},
		{
			name: "Single pack type",
			packs: []domain.PackResult{
				{Size: 250, Quantity: 1},
			},
			expected: "1 x 250",
		},
		{
			name: "Multiple pack types",
			packs: []domain.PackResult{
				{Size: 5000, Quantity: 2},
				{Size: 2000, Quantity: 1},
				{Size: 250, Quantity: 1},
			},
			expected: "2 x 5000, 1 x 2000, 1 x 250",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := domain.FormatPacksDisplay(tt.packs)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidatePackSize(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		expectError bool
	}{
		{
			name:        "Valid size",
			size:        250,
			expectError: false,
		},
		{
			name:        "Zero size",
			size:        0,
			expectError: true,
		},
		{
			name:        "Negative size",
			size:        -100,
			expectError: true,
		},
		{
			name:        "Large valid size",
			size:        10000,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidatePackSize(tt.size)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Helper function to compare pack results regardless of order
func packsEqual(a, b []domain.PackResult) bool {
	if len(a) != len(b) {
		return false
	}

	aMap := make(map[int]int)
	bMap := make(map[int]int)

	for _, pack := range a {
		aMap[pack.Size] = pack.Quantity
	}

	for _, pack := range b {
		bMap[pack.Size] = pack.Quantity
	}

	for size, qty := range aMap {
		if bMap[size] != qty {
			return false
		}
	}

	return true
}