package convention

import (
	"testing"
	"time"

	"github.com/sebdah/goldie/v2"
	"github.com/stretchr/testify/assert"

	"github.com/haunt98/changeloguru/internal/git"
)

func TestNewCommit(t *testing.T) {
	tests := []struct {
		name    string
		c       git.Commit
		wantErr error
	}{
		{
			name: "Commit message with not character to draw attention to breaking change",
			c: git.Commit{
				Message: "refactor!: drop support for Node 6",
			},
		},
		{
			name: "Commit message with no body",
			c: git.Commit{
				Message: "docs: correct spelling of CHANGELOG",
			},
		},
		{
			name: "Commit message with scope",
			c: git.Commit{
				Message: "feat(lang): add polish language",
			},
		},
		{
			name: "Commit message with scope",
			c: git.Commit{
				Message: "feat(bump00): allow bump minor",
			},
		},
		{
			name: "Uppercase",
			c: git.Commit{
				Message: "REFACTOR!: drop support for Node 6",
			},
		},
		{
			name: "Mixedcase",
			c: git.Commit{
				Message: "Docs: correct spelling of CHANGELOG",
			},
		},
		{
			name: "Misc",
			c: git.Commit{
				Message: "random git message",
			},
		},
		{
			name: "Misc with author date",
			c: git.Commit{
				Message: "random git message",
				Author: git.Author{
					When: time.Date(2020, 4, 1, 0, 0, 0, 0, time.Local),
				},
			},
		},
		{
			name: "Scope with dash",
			c: git.Commit{
				Message: "feat(user-auth): add login",
			},
		},
		{
			name: "Scope with slash",
			c: git.Commit{
				Message: "feat(api/v2): add endpoint",
			},
		},
		{
			name: "Scope with dots",
			c: git.Commit{
				Message: "fix(v1.2): correct bug",
			},
		},
		{
			name: "Scope with spaces",
			c: git.Commit{
				Message: "feat( api core ): add feature",
			},
		},
		{
			name: "Breaking change with scope",
			c: git.Commit{
				Message: "feat(api/v2)!: drop old API",
			},
		},
		{
			name: "Revert commit",
			c: git.Commit{
				Message: `Revert "feat: add x"`,
			},
		},
		{
			name: "Merge commit message",
			c: git.Commit{
				Message: "Merge branch 'fix(api): broken'",
			},
		},
		{
			name: "WIP prefix",
			c: git.Commit{
				Message: "WIP: feat: stuff",
			},
		},
		{
			name: "CRLF commit message",
			c: git.Commit{
				Message: "feat(crlf): works\r\n",
			},
		},
		{
			name:    "Empty commit",
			wantErr: ErrEmptyCommit,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := goldie.New(t)

			gotResult, gotErr := NewCommit(tc.c)
			assert.Equal(t, tc.wantErr, gotErr)
			if tc.wantErr != nil {
				return
			}
			g.AssertJson(t, t.Name(), gotResult)
		})
	}
}
