package gitw_test

import (
	"strings"
	"testing"

	"github.com/gookit/gitw"
	"github.com/gookit/goutil/x/assert"
)

// `git var GIT_DEFAULT_BRANCH` always prints a name followed by a newline,
// and Var() must not keep that newline.
func TestVar_noTrailingNewline(t *testing.T) {
	v := gitw.Var("GIT_DEFAULT_BRANCH")
	assert.NotEmpty(t, v)
	assert.False(t, strings.ContainsAny(v, "\r\n"), "Var() output should not keep the trailing newline")
}
