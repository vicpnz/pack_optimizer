package main

import (
	"sort"
)

// let's consider this as the safe maximum memory allocation for Dynamic Programming arrays
const MaxSafeMemorySlots = 100_000

func main() {
	//packs := []int{23, 31, 53}
	packs := []int{3, 5, 7}

	sort.Ints(packs)

	minPack := packs[0]
	maxPack := packs[len(packs)-1]

	// for [32 items with packs of 3, 5, 7] = 21
	threshold := minPack * maxPack

	if threshold > MaxSafeMemorySlots {
		threshold = MaxSafeMemorySlots
	}

	// should be enough
	limit := threshold + maxPack

	// initialize Dynamic Programming arrays
	minPacks := make([]int, limit+1)
	lastPack := make([]int, limit+1)

	// build lookup tables
	for i := range minPacks {
		minPacks[i] = -1
	}
	minPacks[0] = 0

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
	// Debug: 32 items with packs of 3, 5, 7
	// 		idx: [0  1  2 3  4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28]
	// minPacks: [0 -1 -1 1 -1 1 2 1 2 3  2  3  2  3  2  3  4  3  4  3  4  3  4  5  4  5  4  5  4]
	// lastPack: [0  0  0 3  0 5 3 7 3 3  3  3  5  3  7  3  3  3  3  5  3  7  3  3  3  3  5  3  7]
	// for 32 items, optimalTarget is 25
	// 	  trace: [25-3] -> [22-3] -> [19-5] -> [14-7] -> [7-7] -> [0]
	// 		sum: 3 + 3 + 5 + 7 + 7 + {1 maxPack bulk: 7} = 32

	//orderQuantity := 500_000
	itemsCount := 32
	// 1. Separate bulk packs from remainder
	bulkCount := 0
	remaining := itemsCount
	if itemsCount > threshold {
		// (32 - 21) / 7 = 1
		bulkCount = (itemsCount - threshold) / maxPack
		// 32 - (1 * 7) = 25
		remaining = itemsCount - (bulkCount * maxPack)
	}

	// 2. Find optimal combination for the remaining quantity
	optimalTarget := remaining
	for target := remaining; target <= limit; target++ {
		if minPacks[target] >= 0 {
			optimalTarget = target
			break
		}
	}

	// 3. Reconstruct pack combination
	packCounts := make(map[int]int)
	current := optimalTarget
	for current > 0 {
		pack := lastPack[current]
		packCounts[pack]++
		current -= pack
	}

	// 4. Add bulk packs to the result
	if bulkCount > 0 {
		packCounts[maxPack] += bulkCount
	}

	// Output the result (for demonstration purposes)
	for packSize, count := range packCounts {
		println("Pack Size:", packSize, "Count:", count)
	}

}
