package convention

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/make-go-great/date-go"

	"github.com/haunt98/changeloguru/internal/git"
)

const (
	leftScope  = "("
	rightScope = ")"
)

var (
	ErrEmptyCommit = errors.New("empty commit")

	// Self build
	headerRegex = regexp.MustCompile(`^(?P<type>[a-zA-Z]+)(?:\((?P<scope>[^)\r\n]+)\))?(?P<attention>!)?:\s(?P<description>.+)$`)
)

type OptionFn func(*Commit) error

func GetRawHeader(gitCommit git.Commit) OptionFn {
	return func(c *Commit) error {
		if gitCommit.Message == "" {
			return ErrEmptyCommit
		}

		message := strings.TrimSpace(gitCommit.Message)
		c.RawHeader, _, _ = strings.Cut(message, "\n")
		c.RawHeader = strings.TrimSuffix(c.RawHeader, "\r")

		return nil
	}
}

func GetTypeAndScope(gitCommit git.Commit) OptionFn {
	return func(c *Commit) error {
		headerSubmatches := headerRegex.FindStringSubmatch(c.RawHeader)
		if headerSubmatches == nil {
			c.Type = MiscType

			return nil
		}

		c.Type = strings.ToLower(headerSubmatches[1])
		c.Scope = strings.ToLower(headerSubmatches[2])
		c.Scope, _ = strings.CutPrefix(c.Scope, leftScope)
		c.Scope, _ = strings.CutSuffix(c.Scope, rightScope)
		c.Scope = strings.TrimSpace(c.Scope)

		return nil
	}
}

func AddAuthorDate(gitCommit git.Commit) OptionFn {
	return func(c *Commit) error {
		c.RawHeader = fmt.Sprintf("%s (%s)", c.RawHeader, date.FormatDateByDefault(gitCommit.Author.When, time.Local))

		return nil
	}
}
