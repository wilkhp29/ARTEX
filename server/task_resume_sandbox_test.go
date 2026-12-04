package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/sandbox"
)

func newSandboxControlFixture(t *testing.T, runner SandboxClient) (*Manager, *Server, context.CancelFunc, string) {
	t.Helper()
	skipWithoutDSN(t)
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if m.pg == nil {
		db.SkipNoPG(t)
	}
	t.Cleanup(func() { _ = m.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	s := New(ctx, m, t.TempDir(), m.dir, m.dir, WithSandbox(runner, sandbox.ModeRequired))
	t.Cleanup(func() { stopTestServer(t, s, cancel) })
	token, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	return m, s, cancel, token
}

func sandboxControlRequest(t *testing.T, s *Server, token, taskID string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/tasks/"+taskID+"/control", strings.NewReader(`{"action":"resume"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode control response: %v: %s", err, rec.Body.String())
	}
	return rec, body
}

func TestResumeTaskWithoutRunnerReturnsActionableErrorAndKeepsPause(t *testing.T) {
	m, s, _, token := newSandboxControlFixture(t, nil)
	task, err := m.CreateTask("sandbox resume fixture", "safe mock task", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = m.DeleteTask(task.ID, DeleteTaskOptions{}) })
	s.engine.Pause(task.ID, agent.AbortSandboxUnavailable)
	if err := m.ApplyTaskPause(task.ID); err != nil {
		t.Fatal(err)
	}

	rec, body := sandboxControlRequest(t, s, token, task.ID)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("resume without runner status=%d body=%v; want 503", rec.Code, body)
	}
	message, _ := body["error"].(string)
	if !strings.Contains(message, "sandbox runner unavailable") || !strings.Contains(message, "ARTEX_RUNNER_TOKEN") {
		t.Fatalf("resume error does not explain runner configuration: %v", body)
	}
	if !task.lifecycleSnapshot().Paused || task.lifecycleSnapshot().Queued {
		t.Fatalf("failed resume changed task lifecycle: %+v", task.lifecycleSnapshot())
	}
}

func TestTaskStatsDistinguishesQueueBarrierFromUserPause(t *testing.T) {
	runner := &stubSandboxClient{health: sandbox.HealthResponse{OK: true, Docker: true}}
	m, s, _, token := newSandboxControlFixture(t, runner)
	task, err := m.CreateTask("queued stats fixture", "safe mock task", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = m.DeleteTask(task.ID, DeleteTaskOptions{}) })
	if err := m.EnqueueTask(task.ID, "resume"); err != nil {
		t.Fatal(err)
	}
	s.engine.Pause(task.ID, agent.AbortPausedByOrchestrator)

	req := httptest.NewRequest(http.MethodGet, "/api/stats?task="+task.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		EngineMode string `json:"engine_mode"`
		ActiveTask struct {
			Paused bool `json:"paused"`
			Queued bool `json:"queued"`
		} `json:"active_task"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ActiveTask.Paused || !body.ActiveTask.Queued || body.EngineMode != "queued" {
		t.Fatalf("queue was presented as a user pause: %+v", body)
	}
}

func TestResumeWithHealthyRunnerClaimsOpenIntent(t *testing.T) {
	var (
		requestOnce sync.Once
		requestSeen = make(chan struct{})
		releaseOnce sync.Once
		release     = make(chan struct{})
	)
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestOnce.Do(func() { close(requestSeen) })
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-resume-test", "object": "chat.completion", "model": "mock-worker",
			"choices": []map[string]any{{
				"index":         0,
				"message":       map[string]any{"role": "assistant", "content": "Mock execution completed."},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{"prompt_tokens": 5, "completion_tokens": 4, "total_tokens": 9},
		})
	}))
	defer mockLLM.Close()
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	runner := &stubSandboxClient{health: sandbox.HealthResponse{OK: true, Docker: true}}
	m, s, _, token := newSandboxControlFixture(t, runner)
	defer restoreConcurrencySetting(t, m)()
	if err := m.SetConcurrency(false, defaultConcurrencyLimit); err != nil {
		t.Fatal(err)
	}
	profileID, err := m.pg.SaveProfile(&db.LLMProfile{
		Name: "mock-resume-worker", Format: "openai", BaseURL: mockLLM.URL + "/v1",
		Model: "mock-worker", APIKey: "test-only", Streaming: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.pg.DeleteProfile(profileID) })
	task, err := m.CreateTaskWithOptions("resume worker fixture", "exercise a local mock intent", db.TaskCreateOptions{LLMProfileIDs: []int64{profileID}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = m.DeleteTask(task.ID, DeleteTaskOptions{}) })
	if _, err := task.Store.AddNode(db.KindGoal, map[string]any{"text": "Execute local mock intent"}, 8, "open", "test", nil); err != nil {
		t.Fatal(err)
	}
	intentID, err := task.Store.AddIntent(map[string]any{"summary": "Wait for the local mock LLM"}, 8, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	s.engine.Pause(task.ID, agent.AbortSandboxUnavailable)
	if err := m.ApplyTaskPause(task.ID); err != nil {
		t.Fatal(err)
	}

	rec, body := sandboxControlRequest(t, s, token, task.ID)
	if rec.Code != http.StatusOK || body["status"] != "running" || body["paused"] != false {
		t.Fatalf("resume with healthy runner: status=%d body=%v", rec.Code, body)
	}
	deadline := time.Now().Add(5 * time.Second)
	claimed := false
	for time.Now().Before(deadline) {
		node, err := task.Store.GetNode(intentID)
		if err != nil {
			t.Fatal(err)
		}
		if node != nil && node.State == "running" {
			claimed = true
			break
		}
		select {
		case <-requestSeen:
		case <-time.After(10 * time.Millisecond):
		}
	}
	if !claimed {
		t.Fatal("worker did not claim the open intent after resume with healthy runner")
	}
	if !s.engine.Started(task.ID) || s.engine.IsPaused(task.ID) {
		t.Fatalf("engine not running after intent claim: started=%v paused=%v", s.engine.Started(task.ID), s.engine.IsPaused(task.ID))
	}
	releaseOnce.Do(func() { close(release) })
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		node, err := task.Store.GetNode(intentID)
		if err != nil {
			t.Fatal(err)
		}
		if node != nil && node.State != "running" {
			if node.State != "done" {
				t.Fatalf("mock worker returned, but intent settled as %q", node.State)
			}
			runner.mu.Lock()
			executions := len(runner.execs)
			runner.mu.Unlock()
			if executions != 0 {
				t.Fatalf("mock worker unexpectedly invoked sandbox commands: %d", executions)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("worker did not persist a terminal result after the mock LLM response")
}
