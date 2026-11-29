package shfmt

import "mvdan.cc/sh/v3/syntax"

type ShellType int

const (
	ShellTypeAuto ShellType = 1 << iota
	ShellTypePosixCompliant
	ShellTypeZsh
)

func (t ShellType) toShType() syntax.LangVariant {
	switch t {
	case ShellTypeAuto:
		return syntax.LangPOSIX

	case ShellTypePosixCompliant:
		return syntax.LangPOSIX

	case ShellTypeZsh:
		return syntax.LangZsh
	}

	return syntax.LangAuto
}
