package shfmt

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFormat(t *testing.T) {
	testCases := []struct {
		name        string
		in          string
		out         string
		expectedErr error
		opts        *FormattingOptions
	}{
		{
			name: "Format invalid script",
			in:   "echo 'test'>foo",
			out:  "echo 'test' > foo\n",
			opts: &FormattingOptions{
				SpaceRedirects: new(true),
			},
		},
		{
			name: "Single command stays unchanged",
			in:   "echo hello\n",
			out:  "echo hello\n",
		},
		{
			name: "Missing trailing newline gets added",
			in:   "echo hello",
			out:  "echo hello\n",
		},
		{
			name: "Indentation is normalized to tabs by default",
			in:   "if true; then\n    echo hi\nfi\n",
			out:  "if true; then\n\techo hi\nfi\n",
		},
		{
			name: "Indent uses spaces when set",
			in:   "if true; then\n\techo hi\nfi\n",
			out:  "if true; then\n  echo hi\nfi\n",
			opts: &FormattingOptions{
				Indent: uintVal(2),
			},
		},
		{
			name: "Redirections are not spaced by default",
			in:   "echo hi>out.txt\ncat <in.txt\n",
			out:  "echo hi >out.txt\ncat <in.txt\n",
		},
		{
			name: "SpaceRedirects puts a space after redirections",
			in:   "echo hi>out.txt\ncat <in.txt\n",
			out:  "echo hi > out.txt\ncat < in.txt\n",
			opts: &FormattingOptions{
				SpaceRedirects: new(true),
			},
		},
		{
			name: "Binary operators stay on the first line by default",
			in:   "echo a |\necho b\n",
			out:  "echo a |\n\techo b\n",
		},
		{
			name: "BinaryNextLine moves binary operators to the next line",
			in:   "echo a |\necho b\n",
			out:  "echo a \\\n\t| echo b\n",
			opts: &FormattingOptions{
				BinaryNextLine: new(true),
			},
		},
		{
			name: "Switch case bodies are not indented by default",
			in:   "case $x in\nfoo)\necho bar\n;;\nesac\n",
			out:  "case $x in\nfoo)\n\techo bar\n\t;;\nesac\n",
		},
		{
			name: "SwitchCaseIndent indents switch case bodies",
			in:   "case $x in\nfoo)\necho bar\n;;\nesac\n",
			out:  "case $x in\n\tfoo)\n\t\techo bar\n\t\t;;\nesac\n",
			opts: &FormattingOptions{
				SwitchCaseIndent: new(true),
			},
		},
		{
			name: "Function braces stay on the first line by default",
			in:   "f() {\necho hi\n}\n",
			out:  "f() {\n\techo hi\n}\n",
		},
		{
			name: "FunctionNextLine places braces on the next line",
			in:   "f() {\necho hi\n}\n",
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

			t.Logf("got %q", out)
		})
	}
}

func TestFormatParseError(t *testing.T) {
	_, err := Format([]byte("if true; then\necho hi\n"), ShellTypePosixCompliant, nil)
	if err == nil {
		t.Fatal("got error nil, want parse error")
	}

	if !strings.Contains(err.Error(), "failed to parse shell script") {
		t.Fatalf("got error %v, want parse error", err)
	}
}
