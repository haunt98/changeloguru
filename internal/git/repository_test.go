package git

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
)

func TestLog(t *testing.T) {
	dir := t.TempDir()

	gitRepo, err := git.PlainInit(dir, false)
	assert.NoError(t, err)

	w, err := gitRepo.Worktree()
	assert.NoError(t, err)

	sig := &object.Signature{
		Name:  "test",
		Email: "test@example.com",
		When:  time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	var firstHash plumbing.Hash
	for i, msg := range []string{
		"feat: first",
		"feat: second",
		"fix: third",
	} {
		assert.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte(msg), 0o644))

		_, err := w.Add("file.txt")
		assert.NoError(t, err)

		hash, err := w.Commit(msg, &git.CommitOptions{
			Author:    sig,
			Committer: sig,
		})
		assert.NoError(t, err)

		if i == 0 {
			firstHash = hash
		}
	}

	_, err = gitRepo.CreateTag("v0.1.0", firstHash, nil)
	assert.NoError(t, err)

	head, err := gitRepo.Head()
	assert.NoError(t, err)

	_, err = gitRepo.CreateTag("v0.2.0", head.Hash(), nil)
	assert.NoError(t, err)

	tests := []struct {
		name         string
		fromRev      string
		toRev        string
		wantMessages []string
		wantErr      error
	}{
		{
			name: "all commits from HEAD",
			wantMessages: []string{
				"fix: third",
				"feat: second",
				"feat: first",
			},
		},
		{
			name:  "exclude to revision commit",
			toRev: "v0.1.0",
			wantMessages: []string{
				"fix: third",
				"feat: second",
			},
		},
		{
			name:    "git: failed to find to revision in history",
			fromRev: "v0.1.0",
			toRev:   "v0.2.0",
			wantErr: ErrGitRevisionNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &repo{
				gitRepo: gitRepo,
			}

			gotCommits, gotErr := r.Log(tc.fromRev, tc.toRev)
			assert.ErrorIs(t, gotErr, tc.wantErr)
			if tc.wantErr != nil {
				return
			}

			gotMessages := make([]string, 0, len(gotCommits))
			for _, commit := range gotCommits {
				gotMessages = append(gotMessages, commit.Message)
			}

			assert.Equal(t, tc.wantMessages, gotMessages)
		})
	}
}
