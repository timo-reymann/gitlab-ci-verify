package shfmt

import (
	"bytes"
	"errors"
	"testing"
)

// uintVal returns a pointer to the given uint value
func uintVal(val uint) *uint {
	return &val
}

func TestFormattingOptionsToShType(t *testing.T) {
	testCases := []struct {
		name            string
		opts            *FormattingOptions
		wantOptionCount int
	}{
		{
			name:            "Zero value produces no printer options",
			opts:            &FormattingOptions{},
			wantOptionCount: 0,
		},
		{
			name:            "Only BinaryNextLine set produces one printer option",
			opts:            &FormattingOptions{BinaryNextLine: new(false)},
			wantOptionCount: 1,
		},
		{
			name:            "Only FunctionNextLine set produces one printer option",
			opts:            &FormattingOptions{FunctionNextLine: new(true)},
			wantOptionCount: 1,
		},
		{
			name:            "Only Indent set produces one printer option",
			opts:            &FormattingOptions{Indent: uintVal(4)},
			wantOptionCount: 1,
		},
		{
			name:            "Only SpaceRedirects set produces one printer option",
			opts:            &FormattingOptions{SpaceRedirects: new(true)},
			wantOptionCount: 1,
		},
		{
			name:            "Only SwitchCaseIndent set produces one printer option",
			opts:            &FormattingOptions{SwitchCaseIndent: new(true)},
			wantOptionCount: 1,
		},
		{
			name: "All options set produce five printer options",
			opts: &FormattingOptions{
				BinaryNextLine:   new(true),
				FunctionNextLine: new(true),
				Indent:           uintVal(4),
				SpaceRedirects:   new(true),
				SwitchCaseIndent: new(true),
			},
			wantOptionCount: 5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			printerOpts := tc.opts.toShType()
			if len(printerOpts) != tc.wantOptionCount {
				t.Fatalf("got %d printer options, want %d", len(printerOpts), tc.wantOptionCount)
			}
		})
	}
}

func TestFormatWithFormattingOptions(t *testing.T) {
	testCases := []struct {
		name        string
		in          string
		out         string
		expectedErr error
		opts        *FormattingOptions
	}{
		{
			name: "No options keep default formatting",
			in:   "echo a |\necho b\n",
			out:  "echo a |\n\techo b\n",
			opts: &FormattingOptions{},
		},
		{
			name: "BinaryNextLine moves the binary operator to the next line",
			in:   "echo a |\necho b\n",
			out:  "echo a \\\n\t| echo b\n",
			opts: &FormattingOptions{
				BinaryNextLine: new(true),
			},
		},
		{
			name: "No Indent uses tabs",
			in:   "if true\nthen\n echo hi\nfi\n",
			out:  "if true; then\n\techo hi\nfi\n",
			opts: &FormattingOptions{},
		},
		{
			name: "Indent 0 falls back to tabs",
			in:   "if true\nthen\n echo hi\nfi\n",
			out:  "if true; then\n\techo hi\nfi\n",
			opts: &FormattingOptions{
				Indent: uintVal(0),
			},
		},
		{
			name: "Indent uses the set number of spaces",
			in:   "if true\nthen\n echo hi\nfi\n",
			out:  "if true; then\n  echo hi\nfi\n",
			opts: &FormattingOptions{
				Indent: uintVal(2),
			},
		},
		{
			name: "SpaceRedirects puts a space after the redirect operator",
			in:   "echo hi>out.txt\n",
			out:  "echo hi > out.txt\n",
			opts: &FormattingOptions{
				SpaceRedirects: new(true),
			},
		},
		{
			name: "SwitchCaseIndent indents the case bodies",
			in:   "case $x in\na) echo one;;\nesac\n",
			out:  "case $x in\n\ta) echo one ;;\nesac\n",
			opts: &FormattingOptions{
				SwitchCaseIndent: new(true),
			},
		},
		{
			name: "FunctionNextLine places the function opening brace on the next line",
			in:   "f() { echo hi; }\n",
			out:  "f()\n{\n\techo hi\n}\n",
			opts: &FormattingOptions{
				FunctionNextLine: new(true),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := Format([]byte(tc.in), ShellTypePosixCompliant, tc.opts)
			if !errors.Is(err, tc.expectedErr) {
				t.Fatalf("got error %v, want %v", err, tc.expectedErr)
			}

			if !bytes.Equal(out, []byte(tc.out)) {
				t.Fatalf("got %q, want %q", out, tc.out)
			}
		})
	}
}
