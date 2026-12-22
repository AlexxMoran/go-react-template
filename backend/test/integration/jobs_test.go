//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/database"
	"github.com/yourorg/goapp/internal/platform/database/gen"
	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/logger"
	"github.com/yourorg/goapp/internal/user"
	"github.com/yourorg/goapp/internal/user/userapi"
	"github.com/yourorg/goapp/test/testsupport"
)

func TestPurgeExpiredRefreshTokens(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	q := gen.New(pool)

	u, err := user.New(pool).Create(ctx, userapi.CreateParams{
		Email: "tokens@example.com", HashedPassword: "x", Role: authz.RoleUser,
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	createToken(t, q, u.ID, "valid-hash", time.Now().Add(time.Hour))
	createToken(t, q, u.ID, "expired-hash", time.Now().Add(-time.Hour))
	createToken(t, q, u.ID, "revoked-hash", time.Now().Add(time.Hour))
	if err := q.RevokeRefreshToken(ctx, "revoked-hash"); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	deleted, err := q.DeleteExpiredRefreshTokens(ctx)
	if err != nil {
		t.Fatalf("purge: %v", err)
	}
	if deleted != 2 {
		t.Errorf("deleted = %d, want 2 (expired + revoked)", deleted)
	}

	assertTokenExists(t, q, "valid-hash", true)
	assertTokenExists(t, q, "expired-hash", false)
	assertTokenExists(t, q, "revoked-hash", false)
}

func TestJobs_EnqueueAndProcess(t *testing.T) {
	redis := config.RedisConfig{Addr: redisAddr}
	log := logger.New("test", "error")

	worker := jobs.NewWorker(redis, config.JobsConfig{Concurrency: 2}, log)
	processed := make(chan string, 1)
	worker.HandleFunc("test:ping", func(_ context.Context, task *asynq.Task) error {
		processed <- string(task.Payload())
		return nil
	})
	if err := worker.Start(); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	defer worker.Stop()

	client := jobs.NewClient(redis)
	defer func() { _ = client.Close() }()

	if err := client.Enqueue(context.Background(), asynq.NewTask("test:ping", []byte("pong"))); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	select {
	case got := <-processed:
		if got != "pong" {
			t.Errorf("payload = %q, want pong", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("task was not processed within 10s")
	}
}

// A periodic task that fails must not block the runs that follow it. Pinning one
// to a fixed asynq.TaskID does exactly that: the failed task keeps its key in
// retry and then archived state, and every later enqueue is refused for as long
// as it lives there.
func TestJobs_FailedTaskDoesNotBlockTheNextRun(t *testing.T) {
	redis := config.RedisConfig{Addr: redisAddr}
	log := logger.New("test", "error")

	const taskType = "test:periodic"

	worker := jobs.NewWorker(redis, config.JobsConfig{Concurrency: 1}, log)
	attempted := make(chan struct{}, 4)
	worker.HandleFunc(taskType, func(context.Context, *asynq.Task) error {
		attempted <- struct{}{}
		return errors.New("handler failed on purpose")
	})
	if err := worker.Start(); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	defer worker.Stop()

	client := jobs.NewClient(redis)
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	tick := func() error {
		return client.Enqueue(ctx, asynq.NewTask(taskType, nil), asynq.MaxRetry(0))
	}

	if err := tick(); err != nil {
		t.Fatalf("first tick: %v", err)
	}
	awaitAttempt(t, attempted, "first run was never attempted")
	awaitQueueDrained(t, redis)

	if err := tick(); err != nil {
		t.Fatalf("tick after a failed run was refused: %v", err)
	}
	awaitAttempt(t, attempted, "the run after a failure never happened")
}

func awaitAttempt(t *testing.T, attempted <-chan struct{}, message string) {
	t.Helper()
	select {
	case <-attempted:
	case <-time.After(10 * time.Second):
		t.Fatal(message)
	}
}

// The handler signals from inside itself, before asynq records the task as
// finished, so waiting on that signal alone still leaves the task active and
// any completion-time behaviour untested.
func awaitQueueDrained(t *testing.T, redis config.RedisConfig) {
	t.Helper()

	inspector := asynq.NewInspector(asynq.RedisClientOpt{
		Addr: redis.Addr, Password: redis.Password, DB: redis.DB,
	})
	defer func() { _ = inspector.Close() }()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		info, err := inspector.GetQueueInfo("default")
		if err != nil {
			t.Fatalf("queue info: %v", err)
		}
		if info.Active == 0 && info.Pending == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("queue did not drain within 10s")
}

func createToken(t *testing.T, q *gen.Queries, userID int64, hash string, expires time.Time) {
	t.Helper()
	_, err := q.CreateRefreshToken(context.Background(), gen.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: hash,
		ExpiresAt: database.Timestamptz(expires),
	})
	if err != nil {
		t.Fatalf("create token %q: %v", hash, err)
	}
}

func assertTokenExists(t *testing.T, q *gen.Queries, hash string, want bool) {
	t.Helper()
	_, err := q.GetRefreshToken(context.Background(), hash)
	switch {
	case want && err != nil:
		t.Errorf("token %q: expected to exist, got error %v", hash, err)
	case !want && !errors.Is(err, pgx.ErrNoRows):
		t.Errorf("token %q: expected to be gone, got err=%v", hash, err)
	}
}
