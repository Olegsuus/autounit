package model

import "go/types"

type Function struct {
	PkgPath  string
	PkgName  string
	PkgDir   string
	RecvType string
	Name     string
	Params   []types.Type
	Results  []types.Type
	File     string
}

type Package struct {
	PkgPath string
	PkgName string
	PkgDir  string
	Funcs   []Function
}

type Project struct {
	Packages []Package
}
