package favicon

import "testing"

func TestDropMemoryCacheKeepsNegativeEntries(t *testing.T) {
	r := New(t.TempDir())
	r.storeMemory("cached.example", Result{Data: []byte{1, 2, 3}, ContentType: "image/png"})
	r.storeNegative("broken.example")

	r.DropMemoryCache()

	if _, ok := r.lookup("cached.example"); ok {
		t.Fatal("hot cache entry survived DropMemoryCache")
	}
	if r.memory.len() != 0 || r.memory.weight() != 0 {
		t.Fatalf("hot cache len=%d weight=%d after drop", r.memory.len(), r.memory.weight())
	}
	if !r.negativeActive("broken.example") {
		t.Fatal("negative entry was dropped; a broken host would be refetched early")
	}
	r.storeMemory("cached.example", Result{Data: []byte{4}, ContentType: "image/png"})
	if hit, ok := r.lookup("cached.example"); !ok || len(hit.Data) != 1 || r.memory.weight() != 1 {
		t.Fatalf("cache unusable after drop: ok=%v weight=%d", ok, r.memory.weight())
	}
}

func TestLRUClearResetsBudget(t *testing.T) {
	c := newWeightedLRUCache[[]byte](4, 8, func(b []byte) int { return len(b) })
	c.put("a", make([]byte, 5))
	c.put("b", make([]byte, 3))
	c.clear()
	if c.len() != 0 || c.weight() != 0 {
		t.Fatalf("len=%d weight=%d after clear", c.len(), c.weight())
	}
	c.put("c", make([]byte, 8))
	if _, ok := c.get("c"); !ok || c.weight() != 8 {
		t.Fatalf("full budget unavailable after clear: weight=%d", c.weight())
	}
}
