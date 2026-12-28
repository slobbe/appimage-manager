package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const internalPrefix = "github.com/slobbe/appimage-manager/internal/"

func TestLayerImports(t *testing.T) {
	allowed := map[string]map[string]bool{
		"cmd/aim": {"cli": true, "app": true, "infra": true},
		"cli":     {"app": true},
		"app":     {"domain": true},
		"infra":   {"app": true, "domain": true},
	}
	for _, root := range []string{"../../cmd/aim", "../../internal"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			name := strings.TrimPrefix(filepath.ToSlash(path), "../../")
			layer := ""
			if strings.HasPrefix(name, "cmd/aim/") {
				layer = "cmd/aim"
			} else if strings.HasPrefix(name, "internal/") {
				layer = strings.SplitN(strings.TrimPrefix(name, "internal/"), "/", 2)[0]
			}
			for _, spec := range file.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				if !strings.HasPrefix(imp, internalPrefix) {
					continue
				}
				to := strings.SplitN(strings.TrimPrefix(imp, internalPrefix), "/", 2)[0]
				if to != layer && !allowed[layer][to] {
					t.Errorf("%s must not import %s", name, imp)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
