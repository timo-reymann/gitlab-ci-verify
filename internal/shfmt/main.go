package shfmt

import (
	"bytes"
	"errors"

	"mvdan.cc/sh/v3/syntax"
)

func Format(s []byte, t ShellType, options *FormattingOptions) ([]byte, error) {
	parser := syntax.NewParser(syntax.KeepComments(true), syntax.Variant(t.toShType()))
	script, err := parser.Parse(bytes.NewBuffer(s), "shellscript")
	if err != nil {
		return nil, errors.Join(errors.New("failed to parse shell script"), err)
	}

	buf := bytes.NewBuffer([]byte{})
	if options == nil {
		options = &FormattingOptions{}
	}
	printer := syntax.NewPrinter(options.toShType()...)
	err = printer.Print(buf, script)
	if err != nil {
		return nil, errors.Join(errors.New("failed to format shell script"), err)
	}
	return buf.Bytes(), nil
}
