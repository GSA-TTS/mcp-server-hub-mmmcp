package everything_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCG28PreparedEverythingCommand(t *testing.T) {
	dir := t.TempDir()
	entrypoint := filepath.Join(dir, "entrypoint with spaces.js")
	if err := os.WriteFile(entrypoint, []byte("not executed"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A fake executable is only located, never invoked by this configuration test.
	node := filepath.Join(dir, "node")
	if err := os.WriteFile(node, []byte("not executed"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	command, args, err := everythingCommand(entrypoint)
	if err != nil || command != node || !reflect.DeepEqual(args, []string{entrypoint}) {
		t.Fatalf("unexpected prepared command: %q %q %v", command, args, err)
	}
	var decoded []string
	if err := json.Unmarshal([]byte(everythingArguments(args)), &decoded); err != nil || !reflect.DeepEqual(decoded, args) {
		t.Fatal("command argument escaping changed the entrypoint")
	}
}

func TestCG28EverythingExplicitInvalidPathFailsClosed(t *testing.T) {
	for _, path := range []string{t.TempDir(), filepath.Join(t.TempDir(), "missing.js")} {
		if _, _, err := everythingCommand(path); err == nil {
			t.Fatal("invalid explicit entrypoint must not fall back to npx")
		}
	}
}

func TestCG28EverythingDefaultCommand(t *testing.T) {
	dir := t.TempDir()
	npx := filepath.Join(dir, "npx")
	if err := os.WriteFile(npx, []byte("not executed"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	command, args, err := everythingCommand("")
	if err != nil || command != npx || !reflect.DeepEqual(args, []string{"-y", everythingPackageVersion}) {
		t.Fatalf("default command changed: %q %q %v", command, args, err)
	}
	if _, err := exec.LookPath("node"); err == nil {
		t.Fatal("fixture unexpectedly contains node")
	}
}
