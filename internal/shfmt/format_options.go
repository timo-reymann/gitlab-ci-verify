package shfmt

import "mvdan.cc/sh/v3/syntax"

// FormattingOptions for sh(fmt) that get translated into printer options
type FormattingOptions struct {
	// BinaryNextLine will make binary operators appear on the next line when a binary command, such as a pipe, spans multiple lines. A backslash will be used.
	BinaryNextLine *bool `yaml:"binary_next_line,omitempty"`
	// FunctionNextLine will place a function's opening braces on the next line.
	FunctionNextLine *bool `yaml:"function_next_line,omitempty"`
	// Indent sets the number of spaces used for indentation. If set to 0, tabs will be used instead.
	Indent *uint `yaml:"indent,omitempty"`
	// SpaceRedirects will put a space after most redirection operators. The exceptions are '>&', '<&', '>(', and '<('.
	SpaceRedirects *bool `yaml:"space_redirects,omitempty"`
	// SwitchCaseIndent will make switch cases be indented. As such, switch case bodies will be two levels deeper than the switch itself.
	SwitchCaseIndent *bool `yaml:"switch_case_indent,omitempty"`
}

func (f *FormattingOptions) toShType() []syntax.PrinterOption {
	var printerOpts []syntax.PrinterOption

	if f.BinaryNextLine != nil {
		printerOpts = append(printerOpts, syntax.BinaryNextLine(*f.BinaryNextLine))
	}

	if f.FunctionNextLine != nil {
		printerOpts = append(printerOpts, syntax.FunctionNextLine(*f.FunctionNextLine))
	}

	if f.Indent != nil {
		printerOpts = append(printerOpts, syntax.Indent(*f.Indent))
	}

	if f.SpaceRedirects != nil {
		printerOpts = append(printerOpts, syntax.SpaceRedirects(*f.SpaceRedirects))
	}

	if f.SwitchCaseIndent != nil {
		printerOpts = append(printerOpts, syntax.SwitchCaseIndent(*f.SwitchCaseIndent))
	}

	return printerOpts
}
