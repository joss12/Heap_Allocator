package allocator

type BlockHeader struct {
	size   int
	free   bool
	offset int
	next   *BlockHeader
}
