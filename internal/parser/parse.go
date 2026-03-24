package parser

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"

	"golang.org/x/tools/go/packages"

	"github.com/avito-tech/go-mutesting/internal/filter"
)

// ParseFile parses the content of the given file and returns the corresponding ast.File node and its file set for positional information.
// If a fatal error is encountered the error return argument is not nil.
func ParseFile(file string) (*ast.File, *token.FileSet, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}

	return ParseSource(data)
}

// ParseSource parses the given source and returns the corresponding ast.File node and its file set for positional information.
// If a fatal error is encountered the error return argument is not nil.
func ParseSource(data interface{}) (*ast.File, *token.FileSet, error) {
	fset := token.NewFileSet()

	src, err := parser.ParseFile(fset, "", data, parser.ParseComments|parser.AllErrors)
	if err != nil {
		return nil, nil, err
	}

	return src, fset, err
}

// ParseAndTypeCheckFile parses and type-checks the given file, and returns everything interesting about the file.
// If a fatal error is encountered the error return argument is not nil.
func ParseAndTypeCheckFile(file string, collectors []filter.NodeCollector) (*ast.File, *token.FileSet, *types.Package, *types.Info, error) {
	fileAbs, err := filepath.Abs(file)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("Could not absolute the file path of %q: %v", file, err)
	}

	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Tests: true,
	}

	pkgs, err := packages.Load(cfg, "file="+fileAbs)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("Could not load package of file %q: %v", file, err)
	}

	if len(pkgs) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("No packages found for file %q", file)
	}

	var pkg *packages.Package
	for _, p := range pkgs {
		for _, f := range p.GoFiles {
			if f == fileAbs {
				pkg = p
				break
			}
		}
		if pkg != nil {
			break
		}
	}

	if pkg == nil {
		for _, p := range pkgs {
			for _, f := range p.CompiledGoFiles {
				if f == fileAbs {
					pkg = p
					break
				}
			}
			if pkg != nil {
				break
			}
		}
	}

	if pkg == nil {
		pkg = pkgs[0]
	}

	var src *ast.File
	for _, f := range pkg.Syntax {
		if pkg.Fset.Position(f.Pos()).Filename == fileAbs {
			src = f
			break
		}
	}

	if src == nil && len(pkg.Syntax) > 0 {
		for _, f := range pkg.Syntax {
			posFile := pkg.Fset.Position(f.Pos()).Filename
			if filepath.Base(posFile) == filepath.Base(fileAbs) {
				src = f
				break
			}
		}
	}

	if src != nil {
		for _, c := range collectors {
			c.Collect(src, pkg.Fset, fileAbs)
		}
	}

	return src, pkg.Fset, pkg.Types, pkg.TypesInfo, nil
}
