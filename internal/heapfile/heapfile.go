package heapfile
type Heap struct { items []int }
func (h *Heap) Push(v int) { h.items = append(h.items, v) }
func (h *Heap) Pop() int {
	v := h.items[len(h.items)-1]
	h.items = h.items[:len(h.items)-1]
	return v
}
