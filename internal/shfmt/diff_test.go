package shfmt

import (
	"errors"
	"strings"
	"testing"

	"github.com/sergi/go-diff/diffmatchpatch"
)

func TestFormatDiff(t *testing.T) {
	testCases := []struct {
		name        string
		in          string
		expected    []FormatDiffLine
		expectedErr error
		opts        *FormattingOptions
	}{
		{
			name:     "Unchanged script has no diff",
			in:       "echo hello\n",
			expected: []FormatDiffLine{},
		},
		{
			name: "Single line change reports one entry with old and formatted text",
			in:   "echo 'test'>foo\n",
			expected: []FormatDiffLine{
				{Line: 1, Type: diffmatchpatch.DiffInsert, OldText: "echo 'test'>foo\n", Text: "echo 'test' > foo\n"},
			},
			opts: &FormattingOptions{
				SpaceRedirects: new(true),
			},
		},
		{
			name: "Change on a later line reports the original line number",
			in:   "if true; then\n    echo hi\nfi\n",
			expected: []FormatDiffLine{
				{Line: 2, Type: diffmatchpatch.DiffInsert, OldText: "    echo hi\n", Text: "  echo hi\n"},
			},
			opts: &FormattingOptions{
				Indent: uintVal(2),
			},
		},
		{
			name: "Missing trailing newline is a change on the last line",
			in:   "echo hello",
			expected: []FormatDiffLine{
				{Line: 1, Type: diffmatchpatch.DiffInsert, OldText: "echo hello", Text: "echo hello\n"},
			},
		},
		{
			name: "Function brace move reports one entry with all inserted lines",
			in:   "f() { echo hi; }\n",
			expected: []FormatDiffLine{
				{Line: 1, Type: diffmatchpatch.DiffInsert, OldText: "f() { echo hi; }\n", Text: "f()\n{\n\techo hi\n}\n"},
			},
			opts: &FormattingOptions{
				FunctionNextLine: new(true),
			},
		},
		{
			name: "Space indentation is normalized to tabs",
			in:   "if true; then\n    echo hi\nfi\n",
			expected: []FormatDiffLine{
				{Line: 2, Type: diffmatchpatch.DiffInsert, OldText: "    echo hi\n", Text: "\techo hi\n"},
			},
		},
		{
			name: "Multiple spaces between words are collapsed",
			in:   "echo    hi\n",
			expected: []FormatDiffLine{
				{Line: 1, Type: diffmatchpatch.DiffInsert, OldText: "echo    hi\n", Text: "echo hi\n"},
			},
		},
		{
			name: "Trailing whitespace is removed and indentation normalized",
			in:   "echo hi   \nif true; then\n  echo hi \nfi\n",
			expected: []FormatDiffLine{
				{Line: 1, Type: diffmatchpatch.DiffInsert, OldText: "echo hi   \n", Text: "echo hi\n"},
				{Line: 3, Type: diffmatchpatch.DiffInsert, OldText: "  echo hi \n", Text: "\techo hi\n"},
			},
		},
		{
			name: "Extra blank lines are removed",
			in:   "echo a\n\n\n\necho b\n",
			expected: []FormatDiffLine{
				{Line: 3, Type: diffmatchpatch.DiffDelete, OldText: "\n\n", Text: ""},
			},
		},
		{
			name: "Redirection spacing on one line keeps the other lines untouched",
			in:   "echo hi>out.txt\ncat <in.txt\n",
			expected: []FormatDiffLine{
				{Line: 1, Type: diffmatchpatch.DiffInsert, OldText: "echo hi>out.txt\n", Text: "echo hi >out.txt\n"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lines, err := FormatDiff([]byte(tc.in), ShellTypePosixCompliant, tc.opts)
			if !errors.Is(err, tc.expectedErr) {
				t.Fatalf("got error %v, want %v", err, tc.expectedErr)
			}

			if len(lines) != len(tc.expected) {
				t.Fatalf("got %d diff lines %+v, want %d", len(lines), lines, len(tc.expected))
			}

			for idx, got := range lines {
				want := tc.expected[idx]
				if got.Line != want.Line || got.Type != want.Type || got.OldText != want.OldText || got.Text != want.Text {
					t.Fatalf("got diff line %+v, want %+v", got, want)
				}
			}
		})
	}
}

func TestFormatDiffParseError(t *testing.T) {
	_, err := FormatDiff([]byte("if true; then\necho hi\n"), ShellTypePosixCompliant, nil)
	if err == nil {
		t.Fatal("got error nil, want parse error")
	}

	if !strings.Contains(err.Error(), "failed to parse shell script") {
		t.Fatalf("got error %v, want parse error", err)
	}
}
