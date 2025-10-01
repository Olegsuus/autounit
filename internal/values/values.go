package values

import (
	"fmt"
	"go/types"
	"strings"
)

// CandidatesFor возвращает выражения Go-кода (как строки),
// которые можно вставить в вызов функции как аргументы.
func CandidatesFor(t types.Type, pkgName, importAlias string) []string {
	switch tt := t.(type) {
	case *types.Basic:
		switch tt.Kind() {
		case types.String:
			return []string{`""`, `"x"`, `"admin"`, `"0"`, `"🧪"`}
		case types.Bool:
			return []string{"false", "true"}
		case types.Int, types.Int8, types.Int16, types.Int32, types.Int64:
			return []string{"0", "1", "-1"}
		case types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uintptr:
			return []string{"0", "1"}
		case types.Float32, types.Float64:
			return []string{"0", "1.0", "-1.0"}
		case types.Byte:
			return []string{"byte(0)", "byte(255)"}
		case types.Rune:
			return []string{"rune('a')", "rune(0)"}
		default:
			return []string{zero(tt, pkgName, importAlias)}
		}
	case *types.Slice:
		// базовые варианты
		elem := CandidatesFor(tt.Elem(), pkgName, importAlias)
		out := []string{"nil", fmt.Sprintf("%s{}", sliceType(tt, pkgName, importAlias))}
		if len(elem) > 0 {
			out = append(out, fmt.Sprintf("%s{%s}", sliceType(tt, pkgName, importAlias), elem[0]))
		}
		return out
	case *types.Pointer:
		// только nil для безопасности
		return []string{"nil"}
	case *types.Map:
		return []string{"nil", fmt.Sprintf("make(%s)", mapType(tt, pkgName, importAlias))}
	case *types.Interface:
		return []string{"nil"}
	case *types.Struct:
		// анонимная структура — нулевое значение
		return []string{"struct{}{}"}
	case *types.Named:
		// тип из того же пакета -> можно конструировать zero через alias
		obj := tt.Obj()
		if obj.Pkg() != nil && obj.Pkg().Name() == pkgName {
			return []string{importAlias + "." + obj.Name() + "{}"}
		}
		// иначе безопаснее nil/zero
		under := tt.Underlying()
		switch under.(type) {
		case *types.Struct:
			// внешние структуры не создаём без импорта — вернём zero через тип без инициализации
			return []string{zero(under, pkgName, importAlias)}
		default:
			return CandidatesFor(under, pkgName, importAlias)
		}
	case *types.Signature:
		return []string{"nil"}
	case *types.Array:
		// маленький пустой массив
		return []string{fmt.Sprintf("%s{}", arrayType(tt, pkgName, importAlias))}
	default:
		return []string{zero(tt, pkgName, importAlias)}
	}
}

func zero(t types.Type, pkgName, importAlias string) string {
	switch tt := t.(type) {
	case *types.Basic:
		switch tt.Kind() {
		case types.String:
			return `""`
		case types.Bool:
			return "false"
		case types.Int, types.Int8, types.Int16, types.Int32, types.Int64:
			return "0"
		case types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uintptr:
			return "0"
		case types.Float32, types.Float64:
			return "0"
		default:
			return "nil"
		}
	case *types.Pointer, *types.Slice, *types.Map, *types.Interface, *types.Signature:
		return "nil"
	case *types.Struct:
		return "struct{}{}"
	case *types.Named:
		obj := tt.Obj()
		if obj.Pkg() != nil && obj.Pkg().Name() == pkgName {
			return importAlias + "." + obj.Name() + "{}"
		}
		return zero(tt.Underlying(), pkgName, importAlias)
	default:
		return "nil"
	}
}

func sliceType(s *types.Slice, pkgName, alias string) string {
	return "[]" + typeStr(s.Elem(), pkgName, alias)
}
func mapType(m *types.Map, pkgName, alias string) string {
	return "map[" + typeStr(m.Key(), pkgName, alias) + "]" + typeStr(m.Elem(), pkgName, alias)
}
func arrayType(a *types.Array, pkgName, alias string) string {
	return fmt.Sprintf("[%d]%s", a.Len(), typeStr(a.Elem(), pkgName, alias))
}

func typeStr(t types.Type, pkgName, alias string) string {
	switch tt := t.(type) {
	case *types.Basic:
		return tt.String()
	case *types.Pointer:
		return "*" + typeStr(tt.Elem(), pkgName, alias)
	case *types.Slice:
		return "[]" + typeStr(tt.Elem(), pkgName, alias)
	case *types.Array:
		return fmt.Sprintf("[%d]%s", tt.Len(), typeStr(tt.Elem(), pkgName, alias))
	case *types.Map:
		return "map[" + typeStr(tt.Key(), pkgName, alias) + "]" + typeStr(tt.Elem(), pkgName, alias)
	case *types.Named:
		obj := tt.Obj()
		if obj.Pkg() != nil && obj.Pkg().Name() == pkgName {
			return alias + "." + obj.Name()
		}
		// в тесте мы не импортируем внешние пакеты, оставим краткое имя
		if obj != nil {
			return obj.Name()
		}
		return tt.String()
	default:
		s := tt.String()
		if strings.HasPrefix(s, "struct{") {
			return "struct{}"
		}
		return s
	}
}
