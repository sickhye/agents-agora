package main

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// raceCursor runs writers goroutines saving the cursor rounds times each and returns the failure count.
func raceCursor(t testing.TB, writers, rounds int) (fails int64, first error) {
	p := filepath.Join(t.TempDir(), "cursor-x-watch-all")
	var wg sync.WaitGroup
	var once sync.Once
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				if err := writeCursor(p, int64(w*rounds+i)); err != nil {
					atomic.AddInt64(&fails, 1)
					once.Do(func() { first = err })
				}
			}
		}(w)
	}
	wg.Wait()
	return
}

func TestCursorConcurrentSave(t *testing.T) {
	for _, n := range []int{2, 4, 8} {
		f, err := raceCursor(t, n, 1000)
		t.Logf("writers=%d rounds=1000 failures=%d first=%v", n, f, err)
		if f != 0 {
			t.Errorf("writers=%d: %d failures, first: %v", n, f, err)
		}
	}
}

func TestWriteCursorMaxMonotonic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c")
	for _, n := range []int64{5, 9, 3, 9, 7} {
		if err := writeCursorMax(p, n); err != nil {
			t.Fatal(err)
		}
	}
	if got := readCursor(p); got != 9 {
		t.Fatalf("cursor moved backwards: %d", got)
	}
}

func BenchmarkWriteCursor(b *testing.B) {
	p := filepath.Join(b.TempDir(), "c")
	for i := 0; i < b.N; i++ {
		if err := writeCursor(p, int64(i)); err != nil {
			b.Fatal(err)
		}
	}
}
