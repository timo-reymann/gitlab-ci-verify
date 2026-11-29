package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	flag "github.com/spf13/pflag"
	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/buildinfo"
	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/config"
	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/logging"
)

// AutoDetectValue indicates that the value should be detected automatically from a set of sources
var AutoDetectValue = "auto-detect"

// ErrAbort states that the regular execution should be aborted
var ErrAbort = errors.New("abort")

// Configuration for the CLI
type Configuration struct {
	GitLabCiFile       string
	GitlabBaseUrl      string
	GitlabToken        string
	Verbose            bool
	Debug              bool
	ShellcheckFlags    string
	ShellcheckMerged   bool
	Shfmt              bool
	OutputFormat       string
	OutputFile         string
	FailSeverity       string
	ExcludedChecks     []string
	NoLintAPICallInCi  bool
	NoLintAPICall      bool
	LintRef            string
	LintDryRun         bool
	IncludedOPABundles []string
	// ConfigFile holds the parsed config file, nil if none was loaded yet
	ConfigFile *config.Config
	// changedFlags holds the long names of all flags set on the command line
	changedFlags map[string]bool
}

func (conf *Configuration) addBoolFlag(field *bool, long, short string, val bool, usage string) {
	flag.BoolVarP(field, long, short, val, usage)
}

func (conf *Configuration) addStringsFlag(field *[]string, long, short string, val []string, usage string) {
	if short == "" {
		flag.StringSliceVar(field, long, val, usage)
	} else {
		flag.StringSliceVarP(field, long, short, val, usage)
	}
}

func (conf *Configuration) addStringFlag(field *string, long, short, val, usage string) {
	flag.StringVarP(field, long, short, val, usage)
}

func (conf *Configuration) defineFlags() {
	conf.addStringFlag(&conf.GitLabCiFile, "gitlab-ci-file", "", ".gitlab-ci.yml", "The Yaml file used to configure GitLab CI")
	conf.addStringFlag(&conf.GitlabBaseUrl, "gitlab-base-url", "", AutoDetectValue, "Set the gitlab base url explicitly in case detection does not work or your clone and base url differs")
	conf.addStringFlag(&conf.GitlabToken, "gitlab-token", "", "", "Gitlab token to use, if not specified the netrc is evaluated and if that also does not contain credentials, tries to load the environment variable GITLAB_TOKEN")
	conf.addBoolFlag(&conf.Debug, "debug", "", false, "Enable debug output")
	conf.addBoolFlag(&conf.Verbose, "verbose", "", false, "Enable verbose output")
	conf.addStringFlag(&conf.ShellcheckFlags, "shellcheck-flags", "", "", "Pass custom flags to shellcheck")
	conf.addBoolFlag(&conf.ShellcheckMerged, "shellcheck-merged-yaml", "", false, "Also run shellcheck on scripts that only exist in the merged YAML returned by the CI Lint API, e.g. from CI/CD components or with interpolated inputs. These findings have no exact location, they are reported for the entry file and job. Requires the CI Lint API.")
	conf.addBoolFlag(&conf.Shfmt, "shfmt", "", false, "Enable the formatting check for shell scripts with shfmt (finding FMT-1). The check can also be enabled with shfmt.enabled in the .gitlab/ci-verify.yml config file, formatting options live under the shellformat section")
	conf.addStringFlag(&conf.OutputFormat, "format", "f", "text", "Format for the output, valid options are json, table, text and gitlab. If GITLAB_CI_VERIFY_OUTPUT_FORMAT this parameter is ignored")
	conf.addStringFlag(&conf.OutputFile, "output", "o", "", "Write the report to a file instead of stdout")
	conf.addStringFlag(&conf.FailSeverity, "severity", "S", "style", "Set the severity level on which to consider findings as errors and exiting with non zero exit code.")
	conf.addStringsFlag(&conf.ExcludedChecks, "exclude", "E", []string{}, "Exclude the given check codes")
	conf.addBoolFlag(&conf.NoLintAPICall, "no-lint-api", "", false, "Add this flag to skip validating against Pipeline Check API. Please note that checks relying on the merged YAML will also not be executed in that case.")
	conf.addBoolFlag(&conf.NoLintAPICallInCi, "no-lint-api-in-ci", "", false, "Add this flag to avoid validating against Pipeline Check API inside a CI pipeline, as its assumed that running in CI is proof enough the syntax is valid. Please note that checks relying on the merged YAML will also not be executed in that case.")
	conf.addStringFlag(&conf.LintRef, "lint-ref", "", "", "Branch or tag the CI YAML is validated against. When set, the CI Lint API validates in the context of the ref (as a dry run, see --lint-dry-run), so includes and variables like $CI_COMMIT_SHA resolve for the given ref instead of the default branch. Useful to verify feature branches, e.g. --lint-ref \"$CI_COMMIT_REF_NAME\"")
	conf.addBoolFlag(&conf.LintDryRun, "lint-dry-run", "", true, "Whether the CI Lint API runs a pipeline simulation (dry run) when --lint-ref is set. The GitLab API only honors the ref in a dry run, so with --lint-dry-run=false the ref is ignored and a static check is done. A dry run only simulates push pipelines, so e.g. merge request pipelines can fail with \"no visible jobs\". Has no effect without --lint-ref.")
	conf.addStringsFlag(&conf.IncludedOPABundles, "include-opa-bundle", "I", []string{}, "Include remote OPA bundles for checks")
}

func (conf *Configuration) Help() {
	buildinfo.PrintCompactInfo("gitlab-ci-verify", os.Stdout)
	println("gitlab-ci-verify [-options]")
	flag.PrintDefaults()
}

// GitlabBaseUrlOverwrite returns an empty string in case the value should be automatically detected
// or otherwise the value of the cli parameter
func (conf *Configuration) GitlabBaseUrlOverwrite() string {
	if conf.GitlabBaseUrl == AutoDetectValue {
		return ""
	}

	return conf.GitlabBaseUrl
}

func (conf *Configuration) configureLogLevel() {
	if conf.Verbose {
		logging.Level = logging.LevelVerbose
	} else if conf.Debug {
		logging.Level = logging.LevelDebug
	}
}

// Parse the configuration from cli args
func (conf *Configuration) Parse(notice string) error {
	conf.defineFlags()

	isHelp := flag.BoolP("help", "h", false, "Show available commands")
	isVersion := flag.Bool("version", false, "Show version info")
	isLicnese := flag.Bool("license", false, "Show license info")
	flag.Parse()
	conf.recordChangedFlags()
	conf.configureLogLevel()

	if *isHelp {
		conf.Help()
		return ErrAbort
	} else if *isVersion {
		buildinfo.PrintVersionInfo("gitlab-ci-verify", os.Stderr)
		return ErrAbort
	} else if *isLicnese {
		fmt.Println(notice)
		return ErrAbort
	}

	return nil
}

// recordChangedFlags stores the long names of all flags set on the command line
func (conf *Configuration) recordChangedFlags() {
	conf.changedFlags = make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		conf.changedFlags[f.Name] = true
	})
}

// LoadConfigFile reads the config file from the project root and attaches it to the configuration.
// A missing config file is not an error, the configuration then stays empty.
// Values from the config file apply only when the matching flag was not set on the command line.
func (conf *Configuration) LoadConfigFile(projectRoot string) error {
	path := filepath.Join(projectRoot, config.DefaultPath)
	logging.Verbose("load config file", path)

	confFile, err := config.Load(path)
	if err != nil {
		return err
	}

	conf.ConfigFile = confFile
	conf.applyConfigFileDefaults()
	return nil
}

// applyConfigFileDefaults fills the configuration from the loaded config file.
// A value applies only when the matching flag was not set on the command line.
func (conf *Configuration) applyConfigFileDefaults() {
	c := conf.ConfigFile
	if c == nil {
		return
	}

	if c.Shfmt != nil && c.Shfmt.Enabled != nil && !conf.changedFlags["shfmt"] {
		conf.Shfmt = *c.Shfmt.Enabled
	}

	if c.Shellcheck != nil {
		if c.Shellcheck.Flags != nil && !conf.changedFlags["shellcheck-flags"] {
			conf.ShellcheckFlags = *c.Shellcheck.Flags
		}

		if c.Shellcheck.MergedYaml != nil && !conf.changedFlags["shellcheck-merged-yaml"] {
			conf.ShellcheckMerged = *c.Shellcheck.MergedYaml
		}
	}

	if c.Checks != nil {
		if c.Checks.Severity != nil && !conf.changedFlags["severity"] {
			conf.FailSeverity = *c.Checks.Severity
		}

		if len(c.Checks.Exclude) > 0 && !conf.changedFlags["exclude"] {
			conf.ExcludedChecks = c.Checks.Exclude
		}
	}

	if c.Opa != nil && len(c.Opa.Bundles) > 0 && !conf.changedFlags["include-opa-bundle"] {
		conf.IncludedOPABundles = c.Opa.Bundles
	}
}

func (conf *Configuration) IsCIEnv() bool {
	_, set := os.LookupEnv("CI")
	return set
}

// NewConfiguration creates a new configuration
func NewConfiguration() *Configuration {
	return &Configuration{}
}
