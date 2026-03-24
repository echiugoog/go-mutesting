package importing

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/avito-tech/go-mutesting/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestFilesOfArgs(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	for _, test := range []struct {
		args   []string
		expect []string
	}{
		// empty
		{
			[]string{},
			[]string{filepath.Join(cwd, "filepath.go"), filepath.Join(cwd, "import.go")},
		},
		// files
		{
			[]string{"./filepathfixtures/first.go"},
			[]string{filepath.Join(cwd, "filepathfixtures/first.go")},
		},
		// directories
		{
			[]string{"./filepathfixtures"},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
		},
		{
			[]string{"../importing/filepathfixtures"},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
		},
		// packages
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures"},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
		},
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/..."},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
				filepath.Join(cwd, "filepathfixtures/secondfixturespackage/fourth.go"),
			},
		},
	} {
		var opts = &models.Options{}
		got := FilesOfArgs(test.args, opts)

		assert.Equal(t, test.expect, got, fmt.Sprintf("With args: %#v", test.args))
	}
}

func TestPackagesWithFilesOfArgs(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	for _, test := range []struct {
		args   []string
		expect []Package
	}{
		// empty
		{
			[]string{},
			[]Package{{Name: "github.com/avito-tech/go-mutesting/internal/importing", Files: []string{
				filepath.Join(cwd, "filepath.go"),
				filepath.Join(cwd, "import.go"),
			}}},
		},
		// files
		{
			[]string{"./filepathfixtures/first.go"},
			[]Package{{Name: filepath.Join(cwd, "filepathfixtures"), Files: []string{filepath.Join(cwd, "filepathfixtures/first.go")}}},
		},
		// directories
		{
			[]string{"./filepathfixtures"},
			[]Package{{Name: "github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures", Files: []string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			}}},
		},
		{
			[]string{"../importing/filepathfixtures"},
			[]Package{{Name: "github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures", Files: []string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			}}},
		},
		// packages
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures"},
			[]Package{{
				Name: "github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures",
				Files: []string{
					filepath.Join(cwd, "filepathfixtures/fifth.go"),
					filepath.Join(cwd, "filepathfixtures/first.go"),
					filepath.Join(cwd, "filepathfixtures/second.go"),
					filepath.Join(cwd, "filepathfixtures/third.go"),
				},
			}},
		},
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/..."},
			[]Package{
				{
					Name: "github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures",
					Files: []string{
						filepath.Join(cwd, "filepathfixtures/fifth.go"),
						filepath.Join(cwd, "filepathfixtures/first.go"),
						filepath.Join(cwd, "filepathfixtures/second.go"),
						filepath.Join(cwd, "filepathfixtures/third.go"),
					},
				},
				{
					Name: "github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/secondfixturespackage",
					Files: []string{
						filepath.Join(cwd, "filepathfixtures/secondfixturespackage/fourth.go"),
					},
				},
			},
		},
	} {
		var opts = &models.Options{}
		got := PackagesWithFilesOfArgs(test.args, opts)

		assert.Equal(t, test.expect, got, fmt.Sprintf("With args: %#v", test.args))
	}
}

func TestFilesWithSkipWithoutTests(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	for _, test := range []struct {
		args   []string
		expect []string
	}{
		// files
		{
			[]string{"./filepathfixtures/first.go"},
			[]string(nil),
		},
		{
			[]string{"./filepathfixtures/second.go"},
			[]string{filepath.Join(cwd, "filepathfixtures/second.go")},
		},
		// directories
		{
			[]string{"./filepathfixtures"},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
		},
		// packages
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/..."},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
		},
	} {
		var opts = &models.Options{}
		opts.Config.SkipFileWithoutTest = true
		got := FilesOfArgs(test.args, opts)

		assert.Equal(t, test.expect, got, fmt.Sprintf("With args: %#v", test.args))
	}
}

func TestFilesWithSkipWithBuildTagsTests(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	for _, test := range []struct {
		args   []string
		expect []string
	}{
		// files
		{
			[]string{"./filepathfixtures/first.go"},
			[]string(nil),
		},
		{
			[]string{"./filepathfixtures/third.go"},
			[]string(nil),
		},
		{
			[]string{"./filepathfixtures/fifth.go"},
			[]string(nil),
		},
		{
			[]string{"./filepathfixtures/second.go"},
			[]string{filepath.Join(cwd, "filepathfixtures/second.go")},
		},
		// directories
		{
			[]string{"./filepathfixtures"},
			[]string{filepath.Join(cwd, "filepathfixtures/second.go")},
		},
		// packages
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/..."},
			[]string{
				filepath.Join(cwd, "filepathfixtures/second.go"),
			},
		},
	} {
		var opts = &models.Options{}
		opts.Config.SkipFileWithBuildTag = true
		got := FilesOfArgs(test.args, opts)

		assert.Equal(t, test.expect, got, fmt.Sprintf("With args: %#v", test.args))
	}
}

func TestFilesWithExcludedDirs(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	for _, test := range []struct {
		args   []string
		expect []string
		config []string
	}{
		// files
		{
			[]string{"./filepathfixtures/first.go"},
			[]string{filepath.Join(cwd, "filepathfixtures/first.go")},
			[]string(nil),
		},
		{
			[]string{"./filepathfixtures/second.go"},
			[]string(nil),
			[]string{filepath.Join(cwd, "filepathfixtures")},
		},
		{
			[]string{"filepathfixtures/second.go"},
			[]string(nil),
			[]string{filepath.Join(cwd, "filepathfixtures")},
		},
		{
			[]string{"./filepathfixtures/second.go"},
			[]string(nil),
			[]string{filepath.Join(cwd, "filepathfixtures")},
		},
		// directories
		{
			[]string{"./filepathfixtures/..."},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
			[]string{filepath.Join(cwd, "filepathfixtures/secondfixturespackage")},
		},
		{
			[]string{"./filepathfixtures/..."},
			[]string(nil),
			[]string{filepath.Join(cwd, "filepathfixtures")},
		},
		{
			[]string{"./filepathfixtures"},
			[]string(nil),
			[]string{filepath.Join(cwd, "filepathfixtures")},
		},
		{
			[]string{"./filepathfixtures"},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
			[]string(nil),
		},

		//packages
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/..."},
			[]string(nil),
			[]string{filepath.Join(cwd, "filepathfixtures")},
		},
		{
			[]string{"github.com/avito-tech/go-mutesting/internal/importing/filepathfixtures/..."},
			[]string{
				filepath.Join(cwd, "filepathfixtures/fifth.go"),
				filepath.Join(cwd, "filepathfixtures/first.go"),
				filepath.Join(cwd, "filepathfixtures/second.go"),
				filepath.Join(cwd, "filepathfixtures/third.go"),
			},
			[]string{filepath.Join(cwd, "filepathfixtures/secondfixturespackage/")},
		},
	} {
		var opts = &models.Options{}
		opts.Config.ExcludeDirs = test.config

		got := FilesOfArgs(test.args, opts)

		assert.Equal(t, test.expect, got, fmt.Sprintf("With args: %#v", test.args))
	}
}
