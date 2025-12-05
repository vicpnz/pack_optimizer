package pack_optimizer

import "sort"

const MaxSafeMemorySlots = 100_000

// NewOptimizer creates a new optimizer instance
func NewOptimizer(packs []int) *Optimizer {
	if len(packs) == 0 {
		return nil
	}

	// make a copy of the original packs slice and sort it
	packsCopy := make([]int, len(packs))
	copy(packsCopy, packs)
	sort.Ints(packsCopy)

	minPack := packsCopy[0]
	maxPack := packsCopy[len(packsCopy)-1]

	// calculate threshold and limit
	threshold := minPack * maxPack
	if threshold > MaxSafeMemorySlots {
		threshold = MaxSafeMemorySlots
	}
	limit := threshold + maxPack

	// initialize DP arrays
	minPacks := make([]int, limit+1)
	lastPack := make([]int, limit+1)

	// build lookup tables
	for i := range minPacks {
		minPacks[i] = -1
	}
	minPacks[0] = 0

	for i := minPack; i < len(minPacks); i++ {
		for _, pack := range packsCopy {
			if i >= pack && minPacks[i-pack] >= 0 {
				newCount := minPacks[i-pack] + 1
				if minPacks[i] == -1 || newCount < minPacks[i] {
					minPacks[i] = newCount
					lastPack[i] = pack
				}
			}
		}
	}

	return &Optimizer{
		packs:     packsCopy,
		minPack:   minPack,
		maxPack:   maxPack,
		threshold: threshold,
		limit:     limit,
		minPacks:  minPacks,
		lastPack:  lastPack,
	}
}

// Calculate the optimal pack combination for a given item count
func (o *Optimizer) Calculate(itemsCount int) map[int]int {
	if itemsCount <= 0 {
		return make(map[int]int)
	}

	// Separate bulk packs from remainder
	bulkCount := 0
	remaining := itemsCount
	if itemsCount > o.threshold {
		bulkCount = (itemsCount - o.threshold) / o.maxPack
		remaining = itemsCount - (bulkCount * o.maxPack)
	}

	// Find optimal combination for the remaining quantity
	optimalTarget := remaining
	for target := remaining; target <= o.limit; target++ {
		if o.minPacks[target] >= 0 {
			optimalTarget = target
			break
		}
	}

	// Reconstruct pack combination
	packCounts := make(map[int]int)
	current := optimalTarget
	for current > 0 {
		pack := o.lastPack[current]
		packCounts[pack]++
		current -= pack
	}

	// Add bulk packs to the result
	if bulkCount > 0 {
		packCounts[o.maxPack] += bulkCount
	}

	return packCounts
}
