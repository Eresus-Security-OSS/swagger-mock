package skill

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed SKILL.md
var document []byte

// Install puts the bundled skill under root without replacing a different file.
func Install(root string) (string, error) {
	dir := filepath.Join(root, ".agents", "skills", "swagger-mock")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create skill directory: %w", err)
	}

	path := filepath.Join(dir, "SKILL.md")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		existing, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read existing skill: %w", err)
		}
		if !bytes.Equal(existing, document) {
			return "", fmt.Errorf("refusing to overwrite %q: it differs from the bundled skill", path)
		}
		return path, nil
	}
	if err != nil {
		return "", fmt.Errorf("create skill file: %w", err)
	}

	_, writeErr := file.Write(document)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", fmt.Errorf("write skill %q: %w", path, errors.Join(err, os.Remove(path)))
	}
	return path, nil
}
