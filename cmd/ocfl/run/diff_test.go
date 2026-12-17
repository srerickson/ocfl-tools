package run_test

import (
	"path/filepath"
	"testing"

	"github.com/carlmjohnson/be"
)

func TestDiff(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"OCFL_ROOT": root}
	const id = "object-01"
	runOK(t, env, "init-root", "--layout", "0002-flat-direct-storage-layout")
	commitVersion(t, env, id, "first")
	commitVersion(t, env, id, "second")

	t.Run("--object", func(t *testing.T) {
		out := runOK(t, nil, "diff", "--object", filepath.Join(root, id))
		be.Equal(t, "mod: other.txt\n", out)
	})
	t.Run("--id", func(t *testing.T) {
		out := runOK(t, env, "diff", "--id", id, "--versions", "1,2")
		be.Equal(t, "mod: other.txt\n", out)
	})
}
