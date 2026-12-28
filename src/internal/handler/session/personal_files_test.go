package session

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type personalTestStorage struct {
	interfaces.FileService
	objects map[string][]byte
}

func (s personalTestStorage) SaveBytes(_ context.Context, b []byte, tid uint64, name string, _ bool) (string, error) {
	key := fmt.Sprintf("local://%d/%s", tid, name)
	s.objects[key] = bytes.Clone(b)
	return key, nil
}
func (s personalTestStorage) GetFile(_ context.Context, k string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(s.objects[k])), nil
}

// Use the real session & message services, repository filters and HTTP
// download handler. Only the blob store and the model are replaced.
func TestPersonalFilesOwnership(t *testing.T) {
	t.Setenv("SOPHIA_PERSONAL_FILE_AGENTS", "42:one,42:two")
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&types.Session{}, &types.Message{}, &types.MessageArtifactRecord{}))
	require.NoError(t, db.Exec("CREATE TABLE im_channel_sessions (id text, session_id text, tenant_id integer, platform text, deleted_at datetime)").Error)
	sr, mr := repository.NewSessionRepository(db), repository.NewMessageRepository(db)
	fs := personalTestStorage{objects: map[string][]byte{}}
	h := &Handler{fileService: fs,
		sessionService: service.NewSessionService(nil, sr, mr,
			nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, service.HostSandboxManager{}, nil, nil, nil, nil, nil),
		messageService:    service.NewMessageService(mr, sr, nil, nil, nil, nil, nil, nil),
		artifactCollector: service.NewArtifactCollector(nil, fs, nil, nil, service.ArtifactCollectorConfig{}),
	}
	router := newArtifactTestRouter(h)
	user := func(uid string) context.Context {
		c := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(42))
		c = context.WithValue(c, types.UserIDContextKey, uid)
		return types.WithPrincipalAuthSource(c, types.AuthSourceWeb)
	}
	ids := map[string]string{}
	request := func(uid, id, agent string) *qaRequestContext {
		s := &types.Session{ID: id, TenantID: 42, UserID: uid, OwnerAuthSource: types.AuthSourceWeb}
		require.NoError(t, db.Create(s).Error)
		msg, err := mr.CreateMessage(user(uid), &types.Message{SessionID: s.ID, Role: "assistant", RequestID: id})
		require.NoError(t, err)
		ids[id] = s.ID + "/messages/" + msg.ID
		return &qaRequestContext{session: s, sessionID: s.ID, assistantMessage: msg, customAgent: &types.CustomAgent{ID: agent, TenantID: 42, Config: types.CustomAgentConfig{AgentMode: types.AgentModeSmartReasoning}}}
	}
	start := func(q *qaRequestContext) (context.Context, *service.PersonalFileTurn) {
		ctx := h.withPersonalFiles(user(q.session.UserID), q)
		p, _ := types.PrincipalFromContext(ctx)
		ctx = tools.WithToolExecContext(ctx, &tools.ToolExecContext{UserID: p.StorageID(), SessionID: q.sessionID, AssistantMessageID: q.assistantMessage.ID})
		v := service.PersonalFilesForTurn(ctx, q.sessionID, q.assistantMessage.ID)
		require.NotNil(t, v)
		return ctx, v
	}
	call := func(ctx context.Context, turn *service.PersonalFileTurn, verb, body string, ok bool) string {
		for _, tool := range turn.Tools {
			if tool.Name() != verb {
				continue
			}
			r, err := tool.Execute(ctx, json.RawMessage(body))
			require.NoError(t, err)
			require.Equal(t, ok, r.Success, "%s: %s", verb, r.Error)
			return r.Output
		}
		t.Fatalf("missing %s", verb)
		return ""
	}
	download := func(ctx context.Context, sid string) (int, string) {
		r := httptest.NewRequest("GET", "/sessions/"+ids[sid]+"/artifacts/0/download", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	commit := func(ctx context.Context, q *qaRequestContext, v *service.PersonalFileTurn) {
		q.assistantMessage.Artifacts = v.Artifacts()
		require.NoError(t, mr.UpdateMessage(ctx, q.assistantMessage))
	}
	qa := request("alice", "s1", "one")
	for _, ctx := range []context.Context{user("bob"), user(""), types.WithPrincipalAuthSource(user("alice"), types.AuthSourceInternal), types.WithExecutionTenant(user("alice"), 99)} {
		require.Nil(t, service.PersonalFilesForTurn(h.withPersonalFiles(ctx, qa), qa.sessionID, qa.assistantMessage.ID))
	}
	other := request("alice", "s0", "not-enabled")
	require.Nil(t, service.PersonalFilesForTurn(h.withPersonalFiles(user("alice"), other), other.sessionID, other.assistantMessage.ID))
	a, ta := start(qa)
	require.Nil(t, service.PersonalFilesForTurn(a, qa.sessionID, "wrong-turn"))
	const read = "read_personal_file"
	const write = "write_personal_file"
	const edit = "edit_personal_file"
	const name = `{"name":"笔记.md"}`
	const update = `{"name":"笔记.md","old_text":"alice-1","new_text":"alice-2"}`
	for _, bad := range []string{`{"name":"../笔记.md","content":"x"}`, `{"name":"笔记.md","content":"x","user_id":"bob"}`, `{"name":"a.exe","content":"x"}`} {
		call(a, ta, write, bad, false)
	}
	call(a, ta, write, `{"name":"笔记.md","content":"alice-1"}`, true)
	require.Equal(t, "alice-1", call(a, ta, read, name, true))
	commit(a, qa, ta)
	status, data := download(a, "s1")
	require.Equal(t, 200, status)
	require.Equal(t, "alice-1", data)
	qb := request("bob", "s2", "one")
	b, tb := start(qb)
	require.NotContains(t, call(b, tb, "list_personal_files", "{}", true), "笔记")
	call(b, tb, read, name, false)
	call(b, tb, edit, update, false)
	call(b, ta, read, name, false)
	page, err := h.messageService.ListArtifactLibrary(b, &types.ArtifactLibraryQuery{})
	require.NoError(t, err)
	require.Zero(t, page.Total)
	status, data = download(b, "s1")
	require.Equal(t, 404, status)
	require.NotContains(t, data, "alice-1")
	call(b, tb, write, `{"name":"笔记.md","content":"bob"}`, true)
	commit(b, qb, tb)
	qc := request("alice", "s3", "two")
	c, tc := start(qc)
	require.Contains(t, call(c, tc, "list_personal_files", "{}", true), "笔记.md")
	require.Equal(t, "alice-1", call(c, tc, read, name, true))
	call(c, tc, edit, update, true)
	commit(c, qc, tc)
	qd := request("alice", "s4", "one")
	d, td := start(qd)
	require.Equal(t, "alice-2", call(d, td, read, name, true))
	qe := request("bob", "s5", "two")
	e, te := start(qe)
	require.Equal(t, "bob", call(e, te, read, name, true))
	status, data = download(c, "s1")
	require.Equal(t, 200, status)
	require.Equal(t, "alice-1", data)
	status, data = download(c, "s3")
	require.Equal(t, 200, status)
	require.Equal(t, "alice-2", data)
	require.NoError(t, mr.DeleteMessage(c, qc.sessionID, qc.assistantMessage.ID))
	require.Equal(t, "alice-1", call(d, td, read, name, true))
	t.Log("two users + two agents: same-name separation, owner preview/download, peer 404, edit and deletion OK")
}
