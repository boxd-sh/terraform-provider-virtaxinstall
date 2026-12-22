package provider

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A release's installer reads what the provider renders as it reads any
// cluster file: the kept every-name file, and what is rendered from each of
// the example files, each taken by a dry run, which reaches no host.
// VIRTAX_INSTALL names that release's virtax-install and VIRTAX_EXAMPLES its
// example files, as the workflows give them; without VIRTAX_INSTALL the test
// is skipped.
func TestTheReleasesInstallerTakesWhatIsRendered(t *testing.T) {
	installer := os.Getenv("VIRTAX_INSTALL")
	if installer == "" {
		t.Skip("VIRTAX_INSTALL names no release's virtax-install")
	}
	files := map[string]string{"every-name.rendered.toml": everyNameRendered}
	dir := t.TempDir()
	for _, name := range examples {
		text := renderedText(t, readThroughProtocol(t, asSettings(t, readFixture(t, filepath.Join(examplesDir(), name)))))
		path := filepath.Join(dir, "rendered-"+name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		files["rendered from "+name] = path
	}
	for what, path := range files {
		t.Run(what, func(t *testing.T) {
			run := exec.Command(installer, "up", path, "--state", t.TempDir(), "--dry-run")
			said, err := run.CombinedOutput()
			if err != nil {
				t.Fatalf("the installer refuses %s: %v\n%s", what, err, said)
			}
			if !strings.Contains(string(said), "a dry run reaches no host") {
				t.Fatalf("the dry run of %s did not end as a dry run:\n%s", what, said)
			}
		})
	}
}
