package pack_optimizer

// Optimizer holds pre-computed lookup tables to optimize packing
type Optimizer struct {
	packs     []int // sorted packs by size
	minPack   int   // smallest pack
	maxPack   int   // largest pack
	threshold int   // minPack * maxPack
	limit     int   // threshold + maxPack

	// Pre-computed DP lookup tables
	minPacks []int // minimum number of packs needed to reach each quantity
	lastPack []int // last pack used to reach each quantity
}
