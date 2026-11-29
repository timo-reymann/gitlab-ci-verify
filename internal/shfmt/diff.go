package shfmt

import (
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

type FormatDiffLine struct {
	// Line number of the change in the original script (1-based)
	Line int
	// Type of the change, one of DiffEqual, DiffInsert or DiffDelete. A hunk that replaces lines is reported as DiffInsert with the formatted text.
	Type diffmatchpatch.Operation
	// OldText contains the deleted lines from the original script, empty for pure insertions
	OldText string
	// Text contains the inserted lines from the formatted script, empty for pure deletions
	Text string
}

// FormatDiff checks the script line diffs between actual and formatted script.
// The Line numbers refer to the original script.
// Adjacent delete and insert hunks are merged, so each hunk reports one entry.
func FormatDiff(script []byte, s ShellType, options *FormattingOptions) ([]FormatDiffLine, error) {
	formatted, err := Format(script, s, options)
	if err != nil {
		return nil, err
	}

	dmp := diffmatchpatch.New()
	chars1, chars2, lineArray := dmp.DiffLinesToChars(string(script), string(formatted))
	// checklines is false, the texts are already split into lines
	diffs := dmp.DiffCleanupMerge(dmp.DiffMain(chars1, chars2, false))
	diffs = dmp.DiffCharsToLines(diffs, lineArray)

	diffLines := make([]FormatDiffLine, 0)
	// Line of the next original line that the diff reached
	line := 1
	// Start line of the open hunk, 0 means no hunk is open
	hunkLine := 0
	deleted := strings.Builder{}
	inserted := strings.Builder{}
	flushHunk := func() {
		if hunkLine == 0 {
			return
		}

		findingType := diffmatchpatch.DiffDelete
		if inserted.Len() > 0 {
			findingType = diffmatchpatch.DiffInsert
		}

		diffLines = append(diffLines, FormatDiffLine{
			Line:    hunkLine,
			Type:    findingType,
			OldText: deleted.String(),
			Text:    inserted.String(),
		})

		hunkLine = 0
		deleted.Reset()
		inserted.Reset()
	}

	for _, d := range diffs {
		switch d.Type {
		case diffmatchpatch.DiffEqual:
			flushHunk()
			line += countDiffLines(d.Text)
		case diffmatchpatch.DiffDelete:
			if hunkLine == 0 {
				hunkLine = line
			}
			deleted.WriteString(d.Text)
			line += countDiffLines(d.Text)
		case diffmatchpatch.DiffInsert:
			if hunkLine == 0 {
				hunkLine = line
			}
			inserted.WriteString(d.Text)
		}
	}
	flushHunk()

	return diffLines, nil
}

// countDiffLines counts the lines in a diff text. Each line ends with a newline, except the last one.
func countDiffLines(text string) int {
	count := strings.Count(text, "\n")
	if len(text) > 0 && !strings.HasSuffix(text, "\n") {
		count++
	}

	return count
}
