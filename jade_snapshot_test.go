package jade_test

// Rendered HTML is compared with cupaloy snapshots stored under .snapshots/,
// grouped by test and subtest path. Normal test runs fail when a snapshot is
// missing or stale and never write snapshot files. Regenerate snapshots after
// an intentional rendering change with:
//
//	UPDATE_SNAPSHOTS=true go test ./...

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/bradleyjkemp/cupaloy/v2"
)

const (
	snapshotDir          = ".snapshots"
	snapshotFileExt      = ".snap"
	snapshotUpdateEnvVar = "UPDATE_SNAPSHOTS"
)

// renderedSnapshotter writes snapshots only when cupaloy's update mode is
// active. Missing snapshots are rejected before cupaloy runs in normal mode,
// because cupaloy's default create-on-missing behaviour would otherwise write
// files during an ordinary test run.
var renderedSnapshotter = cupaloy.New(
	cupaloy.SnapshotSubdirectory(snapshotDir),
	cupaloy.SnapshotFileExtension(snapshotFileExt),
	cupaloy.EnvVariableName(snapshotUpdateEnvVar),
	cupaloy.CreateNewAutomatically(true),
	cupaloy.FailOnUpdate(false),
)

var snapshotRegistry = struct {
	sync.Mutex
	seen map[string]string
}{seen: map[string]string{}}

// assertRenderedSnapshot compares rendered HTML with the cupaloy snapshot for
// the current test (plus an optional logical name when a test renders several
// outputs). The logical test path maps to .snapshots/<parents>/<leaf>.snap, so
// subtests and separate packages cannot collide.
func assertRenderedSnapshot(t *testing.T, name, rendered string) {
	t.Helper()

	logical := t.Name()
	if name != "" {
		logical += "/" + name
	}
	segments := strings.Split(logical, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			t.Fatalf("invalid snapshot path for %q", logical)
		}
	}

	snapshotRegistry.Lock()
	if previous, ok := snapshotRegistry.seen[logical]; ok {
		snapshotRegistry.Unlock()
		t.Fatalf("snapshot %q was already used by %s", logical, previous)
	}
	snapshotRegistry.seen[logical] = t.Name()
	snapshotRegistry.Unlock()
	t.Cleanup(func() {
		snapshotRegistry.Lock()
		delete(snapshotRegistry.seen, logical)
		snapshotRegistry.Unlock()
	})

	leaf := segments[len(segments)-1]
	dir := filepath.Join(append([]string{snapshotDir}, segments[:len(segments)-1]...)...)
	snapshotPath := filepath.Join(dir, leaf+snapshotFileExt)

	_, updating := os.LookupEnv(snapshotUpdateEnvVar)
	if !updating {
		if _, err := os.Stat(snapshotPath); err != nil {
			if os.IsNotExist(err) {
				t.Fatalf("snapshot %s does not exist; regenerate with %s=true go test ./...", snapshotPath, snapshotUpdateEnvVar)
			}
			t.Fatalf("stat snapshot %s: %v", snapshotPath, err)
		}
	}

	cfg := renderedSnapshotter.WithOptions(cupaloy.SnapshotSubdirectory(dir))
	if err := cfg.SnapshotWithName(leaf, rendered); err != nil {
		t.Fatalf("snapshot %s mismatch: %v", snapshotPath, err)
	}
}
