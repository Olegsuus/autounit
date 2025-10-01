package scan

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/Olegsuus/autounit/internal/model"
)

func Scan(pattern string) (*model.Project, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
			packages.NeedTypes | packages.NeedTypesInfo | packages.NeedModule | packages.NeedDeps,
	}
	pkgs, err := packages.Load(cfg, pattern)
	if err != nil {
		return nil, err
	}
	byPath := map[string]*model.Package{}

	for _, p := range pkgs {
		if len(p.GoFiles) == 0 || p.Name == "" {
			continue
		}
		// пропускаем тестовые пакеты
		if strings.HasSuffix(p.Name, "_test") {
			continue
		}
		dir := filepath.Dir(p.GoFiles[0])
		mp := byPath[p.PkgPath]
		if mp == nil {
			mp = &model.Package{PkgPath: p.PkgPath, PkgName: p.Name, PkgDir: dir}
			byPath[p.PkgPath] = mp
		}
		for i, f := range p.Syntax {
			filename := p.GoFiles[i]
			ast.Inspect(f, func(n ast.Node) bool {
				fd, ok := n.(*ast.FuncDecl)
				if !ok || fd.Body == nil || fd.Name == nil {
					return true
				}
				// пропускаем init / тестовые файлы
				if fd.Name.Name == "init" || strings.HasSuffix(filename, "_test.go") {
					return true
				}

				sig, _ := p.TypesInfo.Defs[fd.Name].Type().(*types.Signature)
				if sig == nil {
					return true
				}
				fn := model.Function{
					PkgPath: p.PkgPath, PkgName: p.Name, PkgDir: dir,
					File: filename,
				}

				// имя (с получателем)
				if fd.Recv != nil && len(fd.Recv.List) > 0 {
					rt := p.TypesInfo.TypeOf(fd.Recv.List[0].Type)
					fn.RecvType = recvBaseName(rt)
					fn.Name = fn.RecvType + "." + fd.Name.Name
				} else {
					fn.Name = fd.Name.Name
				}

				// параметры / результаты
				params := make([]types.Type, sig.Params().Len())
				for i := 0; i < sig.Params().Len(); i++ {
					params[i] = sig.Params().At(i).Type()
				}
				results := make([]types.Type, sig.Results().Len())
				for i := 0; i < sig.Results().Len(); i++ {
					results[i] = sig.Results().At(i).Type()
				}
				fn.Params = params
				fn.Results = results
				mp.Funcs = append(mp.Funcs, fn)
				return true
			})
		}
	}

	out := &model.Project{}
	for _, p := range byPath {
		if len(p.Funcs) == 0 {
			continue
		}
		out.Packages = append(out.Packages, *p)
	}
	return out, nil
}

func recvBaseName(t types.Type) string {
	switch v := t.(type) {
	case *types.Pointer:
		return recvBaseName(v.Elem())
	case *types.Named:
		return v.Obj().Name()
	default:
		return v.String()
	}
}
