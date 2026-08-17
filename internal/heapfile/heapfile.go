package heapfile
import "errors"
var ErrEmpty = errors.New("heap empty")
type Heap struct { items []int }
func (h *Heap) Push(v int) { h.items = append(h.items, v) }
func (h *Heap) Pop() (int, error) {
	if len(h.items) == 0 { return 0, ErrEmpty }
	v := h.items[len(h.items)-1]
	h.items = h.items[:len(h.items)-1]
	return v, nil
}
