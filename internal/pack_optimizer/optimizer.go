package pack_optimizer

import "sort"

const MaxSafeMemorySlots = 100_000

// Calculate the optimal pack combination for a given item count
func Calculate(itemsCount int, packs []int) map[int]int {
	if itemsCount <= 0 {
		return make(map[int]int)
	}

	sort.Ints(packs)

	minPack := packs[0]
	maxPack := packs[len(packs)-1]

	threshold := minPack * maxPack
	if threshold > MaxSafeMemorySlots {
		threshold = MaxSafeMemorySlots
	}

	limit := threshold + maxPack

	// initialize DP arrays
	minPacks := make([]int, limit+1)
	lastPack := make([]int, limit+1)

	for i := range minPacks {
		minPacks[i] = -1
	}
	minPacks[0] = 0

	// build lookup tables
	for i := minPack; i < len(minPacks); i++ {
		for _, pack := range packs {
			if i >= pack && minPacks[i-pack] >= 0 {
				newCount := minPacks[i-pack] + 1
				if minPacks[i] == -1 || newCount < minPacks[i] {
					minPacks[i] = newCount
					lastPack[i] = pack
				}
			}
		}
	}

	// identify bulk packs
	bulkCount := 0
	remaining := itemsCount
	if itemsCount > threshold {
		bulkCount = (itemsCount - threshold) / maxPack
		remaining = itemsCount - (bulkCount * maxPack)
	}

	// find optimal combination for remaining quantity
	optimalTarget := remaining
	for target := remaining; target <= limit; target++ {
		if minPacks[target] >= 0 {
			optimalTarget = target
			break
		}
	}

	// reconstruct
	packCounts := make(map[int]int)
	current := optimalTarget
	for current > 0 {
		pack := lastPack[current]
		packCounts[pack]++
		current -= pack
	}

	// add bulk packs
	if bulkCount > 0 {
		packCounts[maxPack] += bulkCount
	}

	return packCounts
}
