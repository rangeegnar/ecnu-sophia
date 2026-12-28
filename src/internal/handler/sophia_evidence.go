package handler

import (
	"net/http"
	"sort"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// SophiaEvidence is a small read-only window around a citation. The same
// Viewer, retrieve and parent KB guards as GET /chunks/by-id/:id run first.
// Never follow a pointer into another tenant, document or knowledge base.
func (h *ChunkHandler) SophiaEvidence(c *gin.Context) {
	ctx := c.Request.Context()
	center, err := h.service.GetChunkByID(ctx, c.Param("id"))
	if err != nil || center == nil || !center.IsEnabled {
		c.Error(errors.NewNotFoundError("Citation unavailable"))
		return
	}
	rows := []*types.Chunk{center}
	for _, id := range []string{center.PreChunkID, center.NextChunkID} {
		if id == "" || id == center.ID {
			continue
		}
		neighbour, e := h.service.GetChunkByID(ctx, id)
		if e == nil && sameEvidenceDocument(center, neighbour) {
			rows = append(rows, neighbour)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].ChunkIndex < rows[j].ChunkIndex })
	out := make([]gin.H, 0, 3)
	for _, row := range rows {
		out = append(out, gin.H{
			"id": row.ID, "index": row.ChunkIndex, "content": row.Content, "revision": row.ContentRevision,
			"start": row.StartAt, "end": row.EndAt, "index_status": row.IndexStatus,
		})
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
		"center": center.ID, "knowledge_id": center.KnowledgeID,
		"kb": center.KnowledgeBaseID, "window": out,
	}})
}
func sameEvidenceDocument(a, b *types.Chunk) bool {
	return a != nil && b != nil && b.IsEnabled && a.TenantID == b.TenantID &&
		a.KnowledgeBaseID == b.KnowledgeBaseID && a.KnowledgeID == b.KnowledgeID && a.ChunkType == b.ChunkType
}
