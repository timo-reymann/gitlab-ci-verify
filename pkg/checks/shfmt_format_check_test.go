package checks

import (
	"path"
	"testing"

	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/config"
	shfmt "github.com/timo-reymann/gitlab-ci-verify/v2/internal/shfmt"
)

func TestShfmtFormatCheck_Run(t *testing.T) {
	c := ShfmtFormatCheck{}
	testCases := []struct {
		name             string
		file             string
		expectedFindings []CheckFinding
	}{
		{
			name: "Unformatted script",
			file: "withFormattingFinding.yml",
			expectedFindings: []CheckFinding{
				{
					Severity: SeverityStyle,
					Code:     ShfmtFormatFindingCode,
					Line:     3,
					Message:  "[build:script:1] script is not formatted correctly, expected \"echo    hi\\n\" -> \"echo hi\\n\"",
					Link:     "https://gitlab-ci-verify.timo-reymann.de/findings/FMT-1.html",
					File:     "withFormattingFinding.yml",
				},
			},
		},
		{
			name:             "Formatted script has no findings",
			file:             "withoutFormattingFinding.yml",
			expectedFindings: []CheckFinding{},
		},
		{
			name:             "Script with input interpolation is skipped",
			file:             "withInputInterpolation.yml",
			expectedFindings: []CheckFinding{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			checkInput := createCheckInput(t, NewCiYamlFromFile(t, path.Join("test_data", "ci_yamls", tc.file)), path.Join("test_data", "ci_yamls"), tc.file)
			checkInput.Configuration.Shfmt = true
			VerifyFindings(t, tc.expectedFindings, CheckMustSucceed(c.Run(checkInput)))
		})
	}
}

func TestShfmtFormatCheck_RunDisabledByDefault(t *testing.T) {
	c := ShfmtFormatCheck{}

	checkInput := createCheckInput(t, NewCiYamlFromFile(t, path.Join("test_data", "ci_yamls", "withFormattingFinding.yml")), path.Join("test_data", "ci_yamls"), "withFormattingFinding.yml")
	VerifyFindings(t, []CheckFinding{}, CheckMustSucceed(c.Run(checkInput)))
}

func uintVal(val uint) *uint { return &val }

func TestShfmtFormatCheck_RunWithFormattingOptions(t *testing.T) {
	c := ShfmtFormatCheck{}
	file := "withFormattingOptions.yml"

	checkInput := createCheckInput(t, NewCiYamlFromFile(t, path.Join("test_data", "ci_yamls", file)), path.Join("test_data", "ci_yamls"), file)
	checkInput.Configuration.Shfmt = true
	checkInput.Configuration.ConfigFile = &config.Config{
		Shellformat: &shfmt.FormattingOptions{
			SpaceRedirects:   new(true),
			Indent:           uintVal(2),
			SwitchCaseIndent: new(true),
		},
	}

	expectedFindings := []CheckFinding{
		{
			Severity: SeverityStyle,
			Code:     ShfmtFormatFindingCode,
			Line:     3,
			Message:  "[build:script:1] script is not formatted correctly, expected \"echo 'test'>foo\\n\" -> \"echo 'test' > foo\\n\"",
			Link:     "https://gitlab-ci-verify.timo-reymann.de/findings/FMT-1.html",
			File:     file,
		},
		{
			Severity: SeverityStyle,
			Code:     ShfmtFormatFindingCode,
			Line:     3,
			Message:  "[build:script:3] script is not formatted correctly, expected \"echo hi\\n\" -> \"  echo hi\\n\"",
			Link:     "https://gitlab-ci-verify.timo-reymann.de/findings/FMT-1.html",
			File:     file,
		},
		{
			Severity: SeverityStyle,
			Code:     ShfmtFormatFindingCode,
			Line:     3,
			Message:  "[build:script:6] script is not formatted correctly, expected \"foo)\\necho bar\\n;;\\n\" -> \"  foo)\\n    echo bar\\n    ;;\\n\"",
			Link:     "https://gitlab-ci-verify.timo-reymann.de/findings/FMT-1.html",
			File:     file,
		},
	}

	VerifyFindings(t, expectedFindings, CheckMustSucceed(c.Run(checkInput)))
}
