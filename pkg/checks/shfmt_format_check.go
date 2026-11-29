package checks

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	ci_yaml2 "github.com/timo-reymann/gitlab-ci-verify/v2/internal/gitlab/ci-yaml"
	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/logging"
	shfmt "github.com/timo-reymann/gitlab-ci-verify/v2/internal/shfmt"
)

// ShfmtFormatFindingCode is the shared finding code for all formatting findings
const ShfmtFormatFindingCode = "FMT-1"

// ShfmtFormatCheck verifies that shell scripts match the shfmt formatting
type ShfmtFormatCheck struct{}

func (s ShfmtFormatCheck) Run(i *CheckInput) ([]CheckFinding, error) {
	if !i.Configuration.Shfmt {
		return []CheckFinding{}, nil
	}

	findings := make([]CheckFinding, 0)

	for jobWithScripts := range ci_yaml2.ExtractScripts(i.VirtualCiYaml.Combined.ParsedYamlDoc) {
		for _, key := range slices.Sorted(maps.Keys(jobWithScripts.ScriptParts)) {
			lines, joinedScript := ci_yaml2.Concat(jobWithScripts.ScriptParts[key])
			// Scripts with input interpolations are rewritten by GitLab before they run, so their formatting is not verified
			if inputInterpolation.Match(joinedScript) {
				continue
			}

			diffLines, err := shfmt.FormatDiff(joinedScript, shfmt.ShellTypeAuto, s.formattingOptions(i))
			if err != nil {
				logging.Warn("Failed to format script in job", jobWithScripts.JobName, key)
				continue
			}

			for _, diff := range diffLines {
				finding, ok := s.createFinding(i, lines, jobWithScripts.JobName, key, diff)
				if !ok {
					continue
				}
				findings = append(findings, finding)
			}
		}
	}

	return findings, nil
}

func (s ShfmtFormatCheck) formattingOptions(i *CheckInput) *shfmt.FormattingOptions {
	if i.Configuration == nil || i.Configuration.ConfigFile == nil {
		return nil
	}

	return i.Configuration.ConfigFile.Shellformat
}

// createFinding converts a single diff hunk into a finding. It returns false if the line cannot be resolved.
func (s ShfmtFormatCheck) createFinding(i *CheckInput, lines []ci_yaml2.ScriptPartLine, jobName, key string, diff shfmt.FormatDiffLine) (CheckFinding, bool) {
	lineIdx := diff.Line - 1
	if lineIdx < 0 {
		return CheckFinding{}, false
	}
	// handle cases where the diff reaches past the last script line, e.g., trailing line insertions
	if lineIdx >= len(lines) {
		lineIdx = len(lines) - 1
	}

	loc := i.ResolveLocation(lines[lineIdx].Node.Line)
	if loc == nil {
		return CheckFinding{}, false
	}

	oldText := strings.TrimRight(diff.OldText, "\n")
	newText := strings.TrimRight(diff.Text, "\n")

	return CheckFinding{
		Severity: SeverityStyle,
		Code:     ShfmtFormatFindingCode,
		Line:     loc.Line + 1,
		Message:  fmt.Sprintf("[%s:%s:%d] script is not formatted correctly, expected '%s' -> '%s'", jobName, key, diff.Line, oldText, newText),
		Link:     fmt.Sprintf("https://gitlab-ci-verify.timo-reymann.de/findings/%s.html", ShfmtFormatFindingCode),
		File:     loc.File,
	}, true
}
