package handler

import (
	"github.com/Tencent/WeKnora/internal/types"
	"testing"
)

func TestSophiaNeighbourGuard(t *testing.T) {
	a := types.Chunk{TenantID: 1, ID: "A", KnowledgeBaseID: "library", KnowledgeID: "book", IsEnabled: true}
	b := a
	b.ID = "B"
	if !sameEvidenceDocument(&a, &b) || sameEvidenceDocument(&a, nil) {
		t.Error("neighbour mismatch")
	}
	for _, change := range []func(*types.Chunk){
		func(x *types.Chunk) { x.TenantID++ }, func(x *types.Chunk) { x.KnowledgeID = "other" },
		func(x *types.Chunk) { x.KnowledgeBaseID = "other" }, func(x *types.Chunk) { x.IsEnabled = false },
		func(x *types.Chunk) { x.ChunkType = "summary" },
	} {
		c := b
		change(&c)
		if sameEvidenceDocument(&a, &c) {
			t.Fatal("cross-boundary evidence")
		}
	}
}
