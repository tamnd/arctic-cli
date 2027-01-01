package arctic

import (
	"context"
	"errors"
	"testing"
)

// Publish creates the dataset it commits to, so it must never pick one itself.
func TestPublishCommitNeedsRepo(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.HFRepo != "" {
		t.Fatalf("default HFRepo = %q, want none", cfg.HFRepo)
	}
	// A cancelled context and a temporary tree keep a regression from doing work.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg.RepoRoot, cfg.WorkDir, cfg.RawDir = t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv(EnvHFToken, "")
	err := Publish(ctx, cfg, PublishOptions{HFCommit: true}, nil)
	if !errors.Is(err, ErrNoHFRepo) {
		t.Fatalf("Publish without a repo: err = %v, want ErrNoHFRepo", err)
	}
}
