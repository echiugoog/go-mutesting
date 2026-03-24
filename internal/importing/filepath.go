package importing

import (
	"fmt"
	"golang.org/x/tools/go/packages"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/avito-tech/go-mutesting/internal/models"
)

var (
	buildTagRegex  = regexp.MustCompile(`(?m)^//(go:build|\s*\+build)`)
	testFileSuffix = "_test.go"
)

func exists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func packagesWithFilesOfArgs(args []string, opts *models.Options) map[string]map[string]struct{} {
	if len(args) == 0 {
		args = []string{"."}
	}

	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles,
		Tests: false,
	}

	pkgsLoaded, err := packages.Load(cfg, args...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "packages.Load error: %v\n", err)
		return nil
	}

	fileLookup := make(map[string]struct{})
	pkgs := make(map[string]map[string]struct{})

	for _, pkg := range pkgsLoaded {
		for _, err := range pkg.Errors {
			fmt.Fprintf(os.Stderr, "package error: %v\n", err)
		}

		for _, filename := range pkg.GoFiles {
			if _, ok := fileLookup[filename]; ok {
				continue
			}

			if len(opts.Config.ExcludeDirs) > 0 {
				dirIsExcluded := false
				for _, exDir := range opts.Config.ExcludeDirs {
					if strings.Contains(filename, strings.TrimPrefix(filepath.Clean(exDir), "."+string(filepath.Separator))) {
						dirIsExcluded = true
						break
					}
				}
				if dirIsExcluded {
					continue
				}
			}

			if strings.HasSuffix(filename, testFileSuffix) {
				continue
			}

			if opts.Config.SkipFileWithoutTest || opts.Config.SkipFileWithBuildTag {
				nameSize := len(filename)
				if nameSize <= 3 {
					continue
				}
				testName := filename[:nameSize-3] + testFileSuffix
				if !exists(testName) {
					continue
				}

				if opts.Config.SkipFileWithBuildTag {
					isBuildTag := regexpSearchInFile(testName, buildTagRegex)
					if isBuildTag {
						continue
					}
				}
			}

			if !exists(filename) {
				continue
			}
			fileLookup[filename] = struct{}{}

			pkgName := pkg.PkgPath
			// fallback if PkgPath is somehow missing or we need dir
			if pkgName == "" || pkgName == "command-line-arguments" {
				pkgName = filepath.Dir(filename)
			}

			p, ok := pkgs[pkgName]
			if !ok {
				p = make(map[string]struct{})
				pkgs[pkgName] = p
			}
			p[filename] = struct{}{}
		}
	}

	return pkgs
}

func regexpSearchInFile(file string, re *regexp.Regexp) bool {
	contents, err := os.ReadFile(file)
	if err == nil {
		return re.MatchString(string(contents))
	}
	return false
}

// FilesOfArgs returns all available Go files given a list of packages, directories and files which can embed patterns.
func FilesOfArgs(args []string, opts *models.Options) []string {
	pkgs := packagesWithFilesOfArgs(args, opts)

	pkgsNames := make([]string, 0, len(pkgs))
	for name := range pkgs {
		pkgsNames = append(pkgsNames, name)
	}
	sort.Strings(pkgsNames)

	var files []string

	for _, name := range pkgsNames {
		var filenames []string
		for name := range pkgs[name] {
			filenames = append(filenames, name)
		}
		sort.Strings(filenames)

		files = append(files, filenames...)
	}

	return files
}

// Package holds file information of a package.
type Package struct {
	Name  string
	Files []string
}

// Packages defines a list of packages.
type Packages []Package

// Len is the number of elements in the collection.
func (p Packages) Len() int { return len(p) }

// Swap swaps the elements with indexes i and j.
func (p Packages) Swap(i, j int) { p[i], p[j] = p[j], p[i] }

// PackagesByName sorts a list of packages by their name.
type PackagesByName struct{ Packages }

// Less reports whether the element with index i should sort before the element with index j.
func (p PackagesByName) Less(i, j int) bool { return p.Packages[i].Name < p.Packages[j].Name }

// PackagesWithFilesOfArgs returns all available Go files sorted by their packages given a list of packages, directories and files which can embed patterns.
func PackagesWithFilesOfArgs(args []string, opts *models.Options) []Package {
	pkgs := packagesWithFilesOfArgs(args, opts)

	r := make([]Package, 0, len(pkgs))
	for name := range pkgs {
		r = append(r, Package{
			Name: name,
		})
	}
	sort.Sort(PackagesByName{r})

	for i := range r {
		var filenames []string
		for name := range pkgs[r[i].Name] {
			filenames = append(filenames, name)
		}
		sort.Strings(filenames)

		r[i].Files = filenames
	}

	return r
}
