package arch

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func imports(t *testing.T, path string) []string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	out := make([]string, 0, len(file.Imports))
	for _, imp := range file.Imports {
		out = append(out, strings.Trim(imp.Path.Value, `"`))
	}
	return out
}

func walkGoFiles(t *testing.T, root string, fn func(path string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == "vendor" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") {
			fn(path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}

func TestDomainIsPure(t *testing.T) {
	root := moduleRoot(t)
	forbidden := []string{
		"github.com/jackc/pgx",
		"/database/gen",
		"net/http",
		"github.com/gin-gonic/gin",
	}

	checked := 0
	walkGoFiles(t, filepath.Join(root, "internal"), func(path string) {
		if filepath.Base(filepath.Dir(path)) != "domain" {
			return
		}
		checked++
		for _, imp := range imports(t, path) {
			for _, bad := range forbidden {
				if strings.Contains(imp, bad) {
					rel, _ := filepath.Rel(root, path)
					t.Errorf("%s: domain package must not import %q (keep it pure)", rel, imp)
				}
			}
		}
	})
	if checked == 0 {
		t.Fatal("no domain package files were checked")
	}
}

func TestApplicationSubpackagesStayTransportFree(t *testing.T) {
	root := moduleRoot(t)
	const ginImport = "github.com/gin-gonic/gin"

	checked := 0
	walkGoFiles(t, filepath.Join(root, "internal"), func(path string) {
		rel, err := filepath.Rel(root, path)
		if err != nil || !isApplicationSubpackage(rel) {
			return
		}
		checked++
		for _, imp := range imports(t, path) {
			if imp == ginImport {
				t.Errorf("%s: application use cases and presenters must not import Gin", rel)
			}
		}
	})

	if checked == 0 {
		t.Fatal("no app/usecase or app/presenter files were checked")
	}
}

func TestModuleBoundaries(t *testing.T) {
	root := moduleRoot(t)
	const modulePrefix = "github.com/yourorg/goapp/internal/"
	exemptSource := map[string]bool{"platform": true, "authz": true, "apperror": true, "arch": true, "app": true}

	internalDir := filepath.Join(root, "internal")
	checked := 0
	walkGoFiles(t, internalDir, func(path string) {
		ownModule := moduleOf(path, internalDir)
		if ownModule == "" || exemptSource[ownModule] {
			return
		}
		for _, imp := range imports(t, path) {
			if !strings.HasPrefix(imp, modulePrefix) {
				continue
			}
			segs := strings.Split(strings.TrimPrefix(imp, modulePrefix), "/")
			target := segs[0]
			if target == ownModule || target == "platform" || target == "authz" || target == "apperror" {
				continue
			}
			if len(segs) >= 2 && segs[1] == target+"api" {
				continue
			}
			rel, _ := filepath.Rel(root, path)
			t.Errorf("%s: module %q may reach module %q only via %s/%sapi, not %q",
				rel, ownModule, target, target, target, imp)
		}
		checked++
	})
	if checked == 0 {
		t.Fatal("no module files were checked")
	}
}

func isApplicationSubpackage(rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] != "app" {
			continue
		}
		return parts[i+1] == "usecase" || parts[i+1] == "presenter"
	}
	return false
}

func moduleOf(path, internalDir string) string {
	rel, err := filepath.Rel(internalDir, path)
	if err != nil {
		return ""
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[0]
}

func TestGinStaysAtHTTPBoundary(t *testing.T) {
	root := moduleRoot(t)
	walkGoFiles(t, filepath.Join(root, "internal"), func(path string) {
		for _, imp := range imports(t, path) {
			if imp != "github.com/gin-gonic/gin" {
				continue
			}
			if isTransportFile(filepath.Base(path)) || isTransportDir(filepath.Base(filepath.Dir(path))) {
				continue
			}
			rel, _ := filepath.Rel(root, path)
			t.Errorf("%s: gin must stay at the HTTP boundary", rel)
		}
	})
}

// Every file in these platform packages is HTTP transport by definition.
func isTransportDir(dir string) bool {
	return dir == "middleware" || dir == "httpx"
}

func isTransportFile(base string) bool {
	allowed := map[string]bool{
		"server.go":          true,
		"server_test.go":     true,
		"handler.go":         true,
		"input.go":           true,
		"routes.go":          true,
		"httpx.go":           true,
		"httpx_test.go":      true,
		"middleware.go":      true,
		"middleware_test.go": true,
		"metrics.go":         true,
	}
	return allowed[base] || strings.HasSuffix(base, "handler_test.go")
}

func TestAsynqStaysAtJobsBoundary(t *testing.T) {
	root := moduleRoot(t)
	found := false
	walkGoFiles(t, filepath.Join(root, "internal"), func(path string) {
		for _, imp := range imports(t, path) {
			if imp != "github.com/hibiken/asynq" {
				continue
			}
			found = true
			if filepath.Base(path) == "jobs.go" || filepath.Base(filepath.Dir(path)) == "jobs" {
				continue
			}
			rel, _ := filepath.Rel(root, path)
			t.Errorf("%s: asynq must stay at the jobs boundary (a jobs.go file or platform/jobs)", rel)
		}
	})
	if !found {
		t.Fatal("no asynq imports found — update TestAsynqStaysAtJobsBoundary")
	}
}

func TestServicesDoNotAuthorize(t *testing.T) {
	root := moduleRoot(t)
	walkGoFiles(t, filepath.Join(root, "internal"), func(path string) {
		if filepath.Base(path) != "service.go" {
			return
		}
		for _, imp := range imports(t, path) {
			if strings.HasSuffix(imp, "/authz") {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s: service must not import authz (authorize at the handler instead)", rel)
			}
		}
	})
}
