package service

import (
	"context"
	"path"
	"time"

	"github.com/Tencent/WeKnora/internal/sandbox"
	"github.com/Tencent/WeKnora/internal/types"
)

// PersonalFileTurn only travels with one authenticated web answer. There is
// no process-wide file namespace, worker credential or host directory.
type PersonalFileTurn struct {
	SessionID, MessageID string
	Tools                []types.Tool
	Artifacts            func() types.MessageArtifacts
}

type personalFileTurnKey struct{}

func WithPersonalFileTurn(ctx context.Context, t *PersonalFileTurn) context.Context {
	return context.WithValue(ctx, personalFileTurnKey{}, t)
}

func PersonalFilesForTurn(ctx context.Context, sid, mid string) *PersonalFileTurn {
	t, _ := ctx.Value(personalFileTurnKey{}).(*PersonalFileTurn)
	if t == nil || sid == "" || mid == "" || t.SessionID != sid || t.MessageID != mid {
		return nil
	}
	return t
}

// SavePersonalText uses the same storage, checksum and resource binding as
// other assistant artifacts. The source path is a logical version key, never
// an OS path. No sandbox manager is consulted or provisioned here.
func (c *ArtifactCollector) SavePersonalText(ctx context.Context, sid, mid, name string, data []byte) (types.MessageArtifact, bool) {
	tenant, ok := types.TenantIDFromContext(ctx)
	if c == nil || c.fileService == nil || !ok || tenant == 0 || PersonalFilesForTurn(ctx, sid, mid) == nil || name == "" || path.Base(name) != name {
		return types.MessageArtifact{}, false
	}
	return c.persistBytes(ctx, sid, mid, tenant, sandbox.RemoteDirEntry{
		Name: name, Path: PersonalArtifactPrefix + name, Size: int64(len(data)), ModTime: time.Now().UTC(),
	}, data, artifactContentHash(data))
}

const PersonalArtifactPrefix = "/personal/"
