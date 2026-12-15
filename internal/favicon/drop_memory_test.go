package favicon

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

// Seed the current page's cache without a network request.
func (r *Resolver) storeMemory(host string, result Result) {
	r.storeIfCurrent(r.generation, host, result)
}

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

func TestDropMemoryCacheDuringFetchPreservesOnlyDiskResult(t *testing.T) {
	r := New(t.TempDir())
	const host = "pending.example"
	started, resume := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(resume) })
	t.Cleanup(release)
	signal := sync.OnceFunc(func() { close(started) })
	r.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		signal()
		select {
		case <-resume:
			return httpResponse(req, 200, pngPixel, nil), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	})
	done := make(chan error, 1)
	go func() {
		_, err := r.Resolve(t.Context(), host)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("fetch did not start")
	}
	r.DropMemoryCache()
	release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, ok := r.lookup(host); ok {
		t.Fatal("old page repopulated memory")
	}
	if _, ok := r.readDisk(host); !ok {
		t.Fatal("disk result lost")
	}
	if _, err := r.Resolve(t.Context(), host); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.lookup(host); !ok {
		t.Fatal("new page failed to populate memory")
	}
}
