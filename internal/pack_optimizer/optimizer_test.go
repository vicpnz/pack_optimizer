package pack_optimizer

import (
	"reflect"
	"testing"
)

func TestNewOptimizer(t *testing.T) {
	tests := []struct {
		name      string
		packSizes []int
		wantNil   bool
	}{
		{
			name:      "Valid pack sizes",
			packSizes: []int{250, 500, 1000},
			wantNil:   false,
		},
		{
			name:      "Empty pack sizes",
			packSizes: []int{},
			wantNil:   true,
		},
		{
			name:      "Nil pack sizes",
			packSizes: nil,
			wantNil:   true,
		},
		{
			name:      "Single pack size",
			packSizes: []int{250},
			wantNil:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			optimizer := NewOptimizer(tt.packSizes)
			if tt.wantNil && optimizer != nil {
				t.Errorf("NewOptimizer() = %v, want nil", optimizer)
			}
			if !tt.wantNil && optimizer == nil {
				t.Errorf("NewOptimizer() = nil, want non-nil")
			}
		})
	}
}

// Tests basic calculation scenarios
func TestCalculate_BasicCases(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	tests := []struct {
		name  string
		items int
		want  map[int]int
	}{
		{
			name:  "1 item - minimum pack",
			items: 1,
			want:  map[int]int{250: 1},
		},
		{
			name:  "Exact match - 250",
			items: 250,
			want:  map[int]int{250: 1},
		},
		{
			name:  "251 items - next pack size",
			items: 251,
			want:  map[int]int{500: 1},
		},
		{
			name:  "Exact match - 500",
			items: 500,
			want:  map[int]int{500: 1},
		},
		{
			name:  "501 items - minimize packs",
			items: 501,
			want:  map[int]int{250: 1, 500: 1},
		},
		{
			name:  "Exact match - 1000",
			items: 1000,
			want:  map[int]int{1000: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := optimizer.Calculate(tt.items)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Calculate(%d) = %v, want %v", tt.items, got, tt.want)
			}
		})
	}
}

// Tests examples from the assignment
func TestCalculate_AssignmentExamples(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	tests := []struct {
		name  string
		items int
		want  map[int]int
	}{
		{
			name:  "Assignment: 1 item",
			items: 1,
			want:  map[int]int{250: 1},
		},
		{
			name:  "Assignment: 250 items",
			items: 250,
			want:  map[int]int{250: 1},
		},
		{
			name:  "Assignment: 251 items",
			items: 251,
			want:  map[int]int{500: 1},
		},
		{
			name:  "Assignment: 501 items",
			items: 501,
			want:  map[int]int{250: 1, 500: 1},
		},
		{
			name:  "Assignment: 12001 items",
			items: 12001,
			want:  map[int]int{250: 1, 2000: 1, 5000: 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := optimizer.Calculate(tt.items)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Calculate(%d) = %v, want %v", tt.items, got, tt.want)
			}

			// verify total items sent
			totalItems := 0
			for packSize, quantity := range got {
				totalItems += packSize * quantity
			}
			if totalItems < tt.items {
				t.Errorf("Total items sent (%d) is less than requested (%d)", totalItems, tt.items)
			}
		})
	}
}

// Tests with different pack configurations
func TestCalculate_CustomPackSizes(t *testing.T) {
	tests := []struct {
		name      string
		packSizes []int
		items     int
		want      map[int]int
	}{
		{
			name:      "Small packs: [23, 31, 53]",
			packSizes: []int{23, 31, 53},
			items:     100,
			want:      map[int]int{23: 2, 53: 1},
		},
		{
			name:      "Powers of 2: [2, 4, 8, 16]",
			packSizes: []int{2, 4, 8, 16},
			items:     25,
			want:      map[int]int{8: 2, 16: 1},
		},
		{
			name:      "Single pack: [100]",
			packSizes: []int{100},
			items:     250,
			want:      map[int]int{100: 3},
		},
		{
			name:      "Prime numbers: [7, 11, 13]",
			packSizes: []int{7, 11, 13},
			items:     25,
			want:      map[int]int{13: 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			optimizer := NewOptimizer(tt.packSizes)
			got := optimizer.Calculate(tt.items)

			// verify we got at least the requested items
			totalItems := 0
			for packSize, quantity := range got {
				totalItems += packSize * quantity
			}

			if totalItems < tt.items {
				t.Errorf("Total items sent (%d) is less than requested (%d)", totalItems, tt.items)
			}

			// verify we're using only valid pack sizes
			for packSize := range got {
				found := false
				for _, validSize := range tt.packSizes {
					if packSize == validSize {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Result contains invalid pack size %d", packSize)
				}
			}
		})
	}
}

// Tests bulk optimization
func TestCalculate_LargeOrders(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	tests := []struct {
		name  string
		items int
	}{
		{
			name:  "Large order: 100,000 items",
			items: 100000,
		},
		{
			name:  "Large order: 500,000 items",
			items: 500000,
		},
		{
			name:  "Large order: 1,000,000 items",
			items: 1000000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := optimizer.Calculate(tt.items)

			// verify we got at least the requested items
			totalItems := 0
			totalPacks := 0
			for packSize, quantity := range got {
				totalItems += packSize * quantity
				totalPacks += quantity
			}

			if totalItems < tt.items {
				t.Errorf("Total items sent (%d) is less than requested (%d)", totalItems, tt.items)
			}

			// for large orders, most should be in largest pack
			if quantity, exists := got[5000]; exists {
				expectedBulk := tt.items / 5000
				if quantity < expectedBulk-1 { // allow some variation
					t.Errorf("Expected bulk packs (~%d), got %d", expectedBulk, quantity)
				}
			}

			t.Logf("Items: %d, Total packs: %d, Total sent: %d", tt.items, totalPacks, totalItems)
		})
	}
}

// Tests edge cases
func TestCalculate_EdgeCases(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	tests := []struct {
		name      string
		items     int
		wantEmpty bool
	}{
		{
			name:      "Zero items",
			items:     0,
			wantEmpty: true,
		},
		{
			name:      "Negative items",
			items:     -5,
			wantEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := optimizer.Calculate(tt.items)

			if tt.wantEmpty && len(got) != 0 {
				t.Errorf("Calculate(%d) = %v, want empty map", tt.items, got)
			}
		})
	}
}

// Verifies rule #2: minimize items sent
func TestCalculate_MinimizeItems(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	tests := []struct {
		name     string
		items    int
		maxItems int // maximum acceptable total items
	}{
		{
			name:     "251 items - should not send 2x250",
			items:    251,
			maxItems: 500, // should be 1x500, not 2x250 (500)
		},
		{
			name:     "1001 items - should not send 2x1000",
			items:    1001,
			maxItems: 1250, // should be 1x1000 + 1x250, not 2x1000
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := optimizer.Calculate(tt.items)

			totalItems := 0
			for packSize, quantity := range got {
				totalItems += packSize * quantity
			}

			if totalItems > tt.maxItems {
				t.Errorf("Calculate(%d) sent %d items (exceeds max %d): %v",
					tt.items, totalItems, tt.maxItems, got)
			}
		})
	}
}

// Vverifies rule #3: minimize number of packs
func TestCalculate_MinimizePacks(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	tests := []struct {
		name     string
		items    int
		maxPacks int // maximum acceptable number of packs
	}{
		{
			name:     "500 items - should use 1x500, not 2x250",
			items:    500,
			maxPacks: 1,
		},
		{
			name:     "1000 items - should use 1x1000, not 2x500",
			items:    1000,
			maxPacks: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := optimizer.Calculate(tt.items)

			totalPacks := 0
			for _, quantity := range got {
				totalPacks += quantity
			}

			if totalPacks > tt.maxPacks {
				t.Errorf("Calculate(%d) used %d packs (exceeds max %d): %v",
					tt.items, totalPacks, tt.maxPacks, got)
			}
		})
	}
}

// Tests that same input produces same output
func TestCalculate_Consistency(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	items := 501
	iterations := 100

	firstResult := optimizer.Calculate(items)

	for i := 0; i < iterations; i++ {
		got := optimizer.Calculate(items)
		if !reflect.DeepEqual(got, firstResult) {
			t.Errorf("Iteration %d: Calculate(%d) = %v, want %v (inconsistent)",
				i, items, got, firstResult)
		}
	}
}

// Ttests that optimizer doesn't modify input
func TestOptimizer_Immutability(t *testing.T) {
	originalPacks := []int{250, 500, 1000}
	copyPacks := make([]int, len(originalPacks))
	copy(copyPacks, originalPacks)

	optimizer := NewOptimizer(originalPacks)
	optimizer.Calculate(500)

	// verify original slice wasn't modified
	if !reflect.DeepEqual(originalPacks, copyPacks) {
		t.Errorf("NewOptimizer modified input slice: got %v, want %v",
			originalPacks, copyPacks)
	}
}

// Benchmarks small orders
func BenchmarkCalculate_Small(b *testing.B) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		optimizer.Calculate(251)
	}
}

// Benchmarks medium orders
func BenchmarkCalculate_Medium(b *testing.B) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		optimizer.Calculate(5000)
	}
}

// Benchmarks large orders
func BenchmarkCalculate_Large(b *testing.B) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	optimizer := NewOptimizer(packSizes)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		optimizer.Calculate(500000)
	}
}

// Benchmarks optimizer creation
func BenchmarkNewOptimizer(b *testing.B) {
	packSizes := []int{250, 500, 1000, 2000, 5000}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewOptimizer(packSizes)
	}
}

// Benchmarks with many pack sizes
func BenchmarkNewOptimizer_ManyPacks(b *testing.B) {
	packSizes := []int{50, 100, 150, 200, 250, 500, 750, 1000, 1500, 2000, 3000, 5000}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewOptimizer(packSizes)
	}
}
