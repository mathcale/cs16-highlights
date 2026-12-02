package architecture

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const (
	coreDir    = "internal/core"
	modulesDir = "internal/modules"
	libDir     = "pkg"
)

var publicPackages = map[string]bool{"gateway": true, "domain": true}

func moduleOf(pkgDir string) (string, bool) {
	rest, ok := strings.CutPrefix(pkgDir, modulesDir+"/")
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(rest, "/")
	return name, name != ""
}

func isCore(pkgDir string) bool {
	return pkgDir == coreDir || strings.HasPrefix(pkgDir, coreDir+"/")
}

func isLib(pkgDir string) bool {
	return pkgDir == libDir || strings.HasPrefix(pkgDir, libDir+"/")
}

type pkgImports map[string][]string

func readImports(t *testing.T, fsys fs.FS, modPath string) pkgImports {
	t.Helper()

	out := pkgImports{}
	fset := token.NewFileSet()

	walk := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}

		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}

		f, err := parser.ParseFile(fset, p, src, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}

		dir := path.Dir(p)
		for _, imp := range f.Imports {
			v, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if rel, ok := strings.CutPrefix(v, modPath+"/"); ok {
				out[dir] = append(out[dir], rel)
			}
		}
		return nil
	}

	for _, root := range []string{"internal", libDir} {
		if _, err := fs.Stat(fsys, root); err != nil {
			continue
		}
		require.NoError(t, fs.WalkDir(fsys, root, walk))
	}

	return out
}

func checkBoundaries(pkgs pkgImports) []string {
	var violations []string

	for dir, imports := range pkgs {
		for _, imp := range imports {
			if isLib(dir) && (imp == "internal" || strings.HasPrefix(imp, "internal/")) {
				violations = append(violations,
					fmt.Sprintf("library package %s imports application package %s", dir, imp))
				continue
			}
			if isCore(dir) && (imp == modulesDir || strings.HasPrefix(imp, modulesDir+"/")) {
				violations = append(violations,
					fmt.Sprintf("core package %s imports module package %s", dir, imp))
				continue
			}

			from, inModule := moduleOf(dir)
			to, toModule := moduleOf(imp)
			if !inModule || !toModule {
				continue
			}

			if from == to {
				gw := path.Join(modulesDir, from, "gateway")
				if dir == gw || strings.HasPrefix(dir, gw+"/") {
					violations = append(violations, fmt.Sprintf(
						"public gateway %s imports its own module package %s", dir, imp))
				}
				continue
			}

			sub := strings.TrimPrefix(imp, path.Join(modulesDir, to))
			sub = strings.TrimPrefix(sub, "/")
			if !publicPackages[sub] {
				violations = append(violations, fmt.Sprintf(
					"module %s (%s) imports %s: only the gateway and domain packages of "+
						"another module are allowed", from, dir, imp))
			}
		}
	}

	sort.Strings(violations)
	return violations
}

func moduleGraph(pkgs pkgImports) map[string][]string {
	edges := map[string]map[string]bool{}

	for dir, imports := range pkgs {
		from, ok := moduleOf(dir)
		if !ok {
			continue
		}
		if edges[from] == nil {
			edges[from] = map[string]bool{}
		}
		for _, imp := range imports {
			if to, ok := moduleOf(imp); ok && to != from {
				edges[from][to] = true
			}
		}
	}

	graph := map[string][]string{}
	for from, tos := range edges {
		for to := range tos {
			graph[from] = append(graph[from], to)
		}
		sort.Strings(graph[from])
	}
	return graph
}

func findCycle(graph map[string][]string) []string {
	const (
		visiting = 1
		done     = 2
	)

	state := map[string]int{}
	var stack []string

	var visit func(n string) []string
	visit = func(n string) []string {
		state[n] = visiting
		stack = append(stack, n)

		for _, next := range graph[n] {
			switch state[next] {
			case visiting:
				i := len(stack) - 1
				for stack[i] != next {
					i--
				}
				return append(append([]string{}, stack[i:]...), next)
			case 0:
				if c := visit(next); c != nil {
					return c
				}
			}
		}

		stack = stack[:len(stack)-1]
		state[n] = done
		return nil
	}

	nodes := make([]string, 0, len(graph))
	for n := range graph {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)

	for _, n := range nodes {
		if state[n] == 0 {
			if c := visit(n); c != nil {
				return c
			}
		}
	}
	return nil
}

func check(t *testing.T, fsys fs.FS, modPath string) []string {
	t.Helper()

	pkgs := readImports(t, fsys, modPath)
	violations := checkBoundaries(pkgs)

	if cycle := findCycle(moduleGraph(pkgs)); cycle != nil {
		violations = append(violations,
			"import cycle between modules: "+strings.Join(cycle, " -> "))
	}
	return violations
}

func repoRoot(t *testing.T) (string, string) {
	t.Helper()

	dir, err := os.Getwd()
	require.NoError(t, err)

	for {
		data, err := fs.ReadFile(os.DirFS(dir), "go.mod")
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if p, ok := strings.CutPrefix(line, "module "); ok {
					return dir, strings.TrimSpace(p)
				}
			}
			t.Fatal("go.mod has no module line")
		}

		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "go.mod not found")
		dir = parent
	}
}

type ArchitectureTestSuite struct {
	suite.Suite
}

func TestArchitecture(t *testing.T) {
	suite.Run(t, new(ArchitectureTestSuite))
}

func (s *ArchitectureTestSuite) TestRealTree() {
	s.Run("should respect every module boundary in this repository", func() {
		root, modPath := repoRoot(s.T())

		s.Empty(check(s.T(), os.DirFS(root), modPath),
			"rules are derived from package paths; see .rules/code-style.md (Import rules)")
	})
}

const mp = "example.com/app"

func file(imports ...string) *fstest.MapFile {
	var b strings.Builder
	b.WriteString("package x\n")
	for _, i := range imports {
		b.WriteString("import _ \"" + mp + "/" + i + "\"\n")
	}
	return &fstest.MapFile{Data: []byte(b.String())}
}

func (s *ArchitectureTestSuite) TestChecker() {
	tests := []struct {
		name string
		fsys fstest.MapFS
		want []string
	}{
		{
			name: "allowed imports pass",
			fsys: fstest.MapFS{
				"internal/modules/a/usecases/u.go": file("internal/core/x",
					"internal/modules/a/domain", "internal/modules/b/gateway",
					"internal/modules/b/domain"),
				"internal/modules/b/gateway/g.go": file("internal/core/x"),
				"internal/core/x/x.go":            file(),
			},
		},
		{
			name: "new module with no config is covered",
			fsys: fstest.MapFS{
				"internal/modules/throwaway/usecases/u.go": file(
					"internal/modules/user/usecases"),
			},
			want: []string{"module throwaway (internal/modules/throwaway/usecases) imports " +
				"internal/modules/user/usecases: only the gateway and domain packages of " +
				"another module are allowed"},
		},
		{
			name: "module root and internal packages are not public",
			fsys: fstest.MapFS{
				"internal/modules/a/module.go": file("internal/modules/b",
					"internal/modules/b/internal/port"),
			},
			want: []string{
				"module a (internal/modules/a) imports internal/modules/b/internal/port: " +
					"only the gateway and domain packages of another module are allowed",
				"module a (internal/modules/a) imports internal/modules/b: only the " +
					"gateway and domain packages of another module are allowed",
			},
		},
		{
			name: "core never imports a module",
			fsys: fstest.MapFS{
				"internal/core/x/x_test.go": file("internal/modules/a/gateway"),
			},
			want: []string{"core package internal/core/x imports module package " +
				"internal/modules/a/gateway"},
		},
		{
			name: "public gateway subpackage is standalone",
			fsys: fstest.MapFS{
				"internal/modules/a/gateway/view/g.go": file("internal/modules/a/domain"),
			},
			want: []string{"public gateway internal/modules/a/gateway/view imports its own " +
				"module package internal/modules/a/domain"},
		},
		{
			name: "public gateway is standalone",
			fsys: fstest.MapFS{
				"internal/modules/a/gateway/g.go": file("internal/modules/a/domain"),
			},
			want: []string{"public gateway internal/modules/a/gateway imports its own " +
				"module package internal/modules/a/domain"},
		},
		{
			name: "cycle between modules is detected",
			fsys: fstest.MapFS{
				"internal/modules/a/usecases/u.go": file("internal/modules/b/gateway"),
				"internal/modules/b/usecases/u.go": file("internal/modules/c/gateway"),
				"internal/modules/c/usecases/u.go": file("internal/modules/a/gateway"),
			},
			want: []string{"import cycle between modules: a -> b -> c -> a"},
		},
		{
			name: "library never imports the application",
			fsys: fstest.MapFS{
				"pkg/goldsrc/demo/d.go": file("pkg/goldsrc/bitio",
					"internal/core/logger", "internal/modules/a/domain"),
				"pkg/goldsrc/bitio/b.go": file(),
			},
			want: []string{
				"library package pkg/goldsrc/demo imports application package " +
					"internal/core/logger",
				"library package pkg/goldsrc/demo imports application package " +
					"internal/modules/a/domain",
			},
		},
		{
			name: "a DAG is not a cycle",
			fsys: fstest.MapFS{
				"internal/modules/a/usecases/u.go": file("internal/modules/b/gateway",
					"internal/modules/c/gateway"),
				"internal/modules/b/usecases/u.go": file("internal/modules/c/gateway"),
				"internal/modules/c/usecases/u.go": file(),
			},
		},
	}

	for _, tt := range tests {
		s.Run("should handle: "+tt.name, func() {
			s.Equal(tt.want, check(s.T(), tt.fsys, mp))
		})
	}
}
