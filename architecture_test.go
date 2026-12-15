package jade_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const moduleImportPath = "github.com/jordanbrauer/jade"

// allowedInternalImports is the documented package dependency graph. Each
// internal package may import only these sibling internal packages (plus the
// standard library, and the explicitly allowed third-party packages below).
var allowedInternalImports = map[string][]string{
	"internal/syntax":  nil,
	"internal/lexer":   {"internal/syntax"},
	"internal/ast":     {"internal/syntax"},
	"internal/expr":    nil,
	"internal/bind":    {"internal/ast", "internal/expr", "internal/lexer", "internal/syntax"},
	"internal/parser":  {"internal/ast", "internal/lexer", "internal/syntax"},
	"internal/loader":  {"internal/ast", "internal/parser", "internal/syntax"},
	"internal/runtime": nil,
	"internal/emit":    {"internal/ast", "internal/runtime", "internal/syntax"},
	"internal/compile": {
		"internal/ast", "internal/bind", "internal/emit", "internal/loader",
		"internal/parser", "internal/runtime", "internal/syntax",
	},
}

// allowedThirdPartyImports lists the only non-stdlib, non-jade third-party
// imports permitted in each package.
var allowedThirdPartyImports = map[string]map[string]bool{
	"internal/compile": {"github.com/yuin/goldmark": true},
}

// forbiddenImports names dependencies a package must never acquire, even when
// they are standard library or otherwise unconstrained by the sibling graph.
var forbiddenImports = map[string]map[string]bool{
	"internal/ast": {
		"io/fs":            true,
		"os":               true,
		"net/http":         true,
		"html/template":    true,
		"path/filepath":    true,
		"internal/emit":    true,
		"internal/runtime": true,
		"internal/loader":  true,
		"internal/compile": true,
		"internal/parser":  true,
		"internal/bind":    true,
	},
}

func TestArchitectureImportBoundaries(t *testing.T) {
	root := moduleRoot(t)
	packages := packageDirs(t, root)
	for _, pkg := range packages {
		t.Run(pkg, func(t *testing.T) {
			if pkg != "." {
				if _, documented := allowedInternalImports[pkg]; !documented {
					t.Fatalf("%s is not documented in the architecture import graph", pkg)
				}
			}
			imports := productionImports(t, filepath.Join(root, filepath.FromSlash(pkg)))
			allowed := stringSet(allowedInternalImports[pkg])
			if pkg == "." {
				allowed = stringSet([]string{"internal/compile", "internal/runtime"})
			}
			thirdParty := allowedThirdPartyImports[pkg]
			forbidden := forbiddenImports[pkg]
			for _, imp := range imports {
				switch {
				case forbidden[imp]:
					t.Errorf("%s imports forbidden dependency %q", pkg, imp)
				case imp == moduleImportPath:
					t.Errorf("%s imports the public jade package", pkg)
				case strings.HasPrefix(imp, moduleImportPath+"/"):
					local := strings.TrimPrefix(imp, moduleImportPath+"/")
					if !allowed[local] {
						t.Errorf("%s imports %q, not allowed by the documented package graph (allowed: %s)", pkg, local, strings.Join(sortedKeys(allowed), ", "))
					}
				case isStdlib(imp):
					// Standard library imports are unrestricted except for the
					// package-specific forbidden list checked first.
				default:
					if !thirdParty[imp] {
						t.Errorf("%s imports third-party package %q; allowed: %s", pkg, imp, strings.Join(sortedKeys(thirdParty), ", "))
					}
				}
			}
		})
	}
}

func TestArchitecturePackageNamingAndStringers(t *testing.T) {
	root := moduleRoot(t)

	// Internal packages must not keep the old jade_ file prefix.
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		if strings.HasPrefix(d.Name(), "jade_") {
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				rel = path
			}
			t.Errorf("internal source file %s keeps the legacy jade_ prefix", filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk internal packages: %v", err)
	}

	// Generated stringers must be colocated with the types they stringify.
	dirs := append([]string{"."}, packageDirs(t, root)...)
	generated := 0
	for _, dir := range dirs {
		abs := filepath.Join(root, filepath.FromSlash(dir))
		entries, err := os.ReadDir(abs)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, "_string.go") {
				continue
			}
			path := filepath.Join(abs, name)
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			if !strings.Contains(string(src), "// Code generated") {
				continue
			}
			generated++
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, src, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			receiver := stringerReceiver(file)
			if receiver == "" {
				t.Errorf("generated stringer %s/%s has no String receiver type", dir, name)
				continue
			}
			if !typeDeclaredInDir(t, abs, file.Name.Name, receiver, name) {
				t.Errorf("generated stringer %s/%s stringifies %s, but that type is not declared in the same package directory", dir, name, receiver)
			}
		}
	}
	if generated == 0 {
		t.Fatal("found no generated stringer files; the stringer placement check would be vacuous")
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return root
}

func packageDirs(t *testing.T, root string) []string {
	t.Helper()
	dirs := []string{"."}
	internal := filepath.Join(root, "internal")
	entries, err := os.ReadDir(internal)
	if err != nil {
		t.Fatalf("read internal packages: %v", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirs = append(dirs, "internal/"+entry.Name())
	}
	sort.Strings(dirs)
	return dirs
}

func productionImports(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	var imports []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("unquote import in %s: %v", name, err)
			}
			imports = append(imports, path)
		}
	}
	sort.Strings(imports)
	return imports
}

func isStdlib(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func stringSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func stringerReceiver(file *ast.File) string {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || fn.Name.Name != "String" {
			continue
		}
		expr := fn.Recv.List[0].Type
		if star, ok := expr.(*ast.StarExpr); ok {
			expr = star.X
		}
		if ident, ok := expr.(*ast.Ident); ok {
			return ident.Name
		}
	}
	return ""
}

func typeDeclaredInDir(t *testing.T, dir, pkgName, typeName, skipFile string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == skipFile {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		if file.Name.Name != pkgName {
			continue
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if ok && ts.Name.Name == typeName {
					return true
				}
			}
		}
	}
	return false
}
