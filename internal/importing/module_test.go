package importing

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/avito-tech/go-mutesting/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestFilesOfArgsModules(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "go-mutesting-module-test-")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	err = os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module example.com/testmod\n\ngo 1.18\n"), 0644)
	assert.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644)
	assert.NoError(t, err)

	// Subpackage
	err = os.Mkdir(filepath.Join(tmpDir, "sub"), 0755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(tmpDir, "sub", "sub.go"), []byte("package sub\n\nfunc Sub() {}\n"), 0644)
	assert.NoError(t, err)

	// Change working directory to tmpDir to test local paths
	saveCwd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(saveCwd)
	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	opts := &models.Options{}

	files := FilesOfArgs([]string{"./..."}, opts)
	assert.Contains(t, files, filepath.Join(tmpDir, "main.go"))
	assert.Contains(t, files, filepath.Join(tmpDir, "sub", "sub.go"))

	files = FilesOfArgs([]string{"example.com/testmod/..."}, opts)
	assert.Contains(t, files, filepath.Join(tmpDir, "main.go"))
	assert.Contains(t, files, filepath.Join(tmpDir, "sub", "sub.go"))
}
