package quorumledger_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	quorumledger "github.com/LYH2263/go-quorumledger"
)

func TestBug04_ConcurrentAppendSeq(t *testing.T) {
	eng := newTestEngine(t, quorumledger.Options{WriteQuorum: 1})
	ctx := context.Background()
	const n = 32
	var wg sync.WaitGroup
	var start sync.WaitGroup
	start.Add(1)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			start.Wait()
			key := fmt.Sprintf("race/%d", i)
			if _, err := eng.Append(ctx, key, []byte("v")); err != nil {
				return
			}
		}(i)
	}
	start.Done()
	wg.Wait()
	if eng.EntryCount() != n {
		t.Fatalf("entry count %d want %d", eng.EntryCount(), n)
	}
	seen := make(map[uint64]struct{})
	for seq := uint64(1); seq <= uint64(n); seq++ {
		ent, err := eng.ReadSeq(ctx, seq)
		if err != nil {
			t.Fatalf("seq %d: %v", seq, err)
		}
		if _, dup := seen[ent.Seq]; dup {
			t.Fatalf("duplicate seq %d", ent.Seq)
		}
		seen[ent.Seq] = struct{}{}
	}
}
