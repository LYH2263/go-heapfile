package heapfile_test
import ("testing"; "github.com/LYH2263/go-heapfile/internal/heapfile")
func TestPopEmpty(t *testing.T) {
	var h heapfile.Heap
	if _, err := h.Pop(); err != heapfile.ErrEmpty { t.Fatalf("err=%v", err) }
}
