package everything_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	everythingPackageVersion = "@modelcontextprotocol/server-everything@2026.8.18"
)

// everythingCommand uses an explicitly prepared fixture without npm resolution.
// An absent entrypoint retains the upstream npx behavior. An invalid explicit
// entrypoint fails closed instead of falling back to a network install.
func everythingCommand(entrypoint string) (string, []string, error) {
	if entrypoint == "" {
		npx, err := exec.LookPath("npx")
		if err != nil {
			return "", nil, fmt.Errorf("npx is required for default Everything integration: %w", err)
		}
		return npx, []string{"-y", everythingPackageVersion}, nil
	}
	abs, err := filepath.Abs(entrypoint)
	if err != nil {
		return "", nil, fmt.Errorf("resolve Everything entrypoint: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", nil, fmt.Errorf("inspect Everything entrypoint: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", nil, fmt.Errorf("Everything entrypoint must be a regular file")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return "", nil, fmt.Errorf("node is required for prepared Everything integration: %w", err)
	}
	return node, []string{abs}, nil
}

// JSON arrays and string escaping are also valid YAML for command arguments.
func everythingArguments(args []string) string {
	data, _ := json.Marshal(args) // A slice of strings cannot fail JSON encoding.
	return string(data)
}
