# CLI Flags

gitlab-ci-verify's behavior can be controlled with various command-line-flags.

You can get a full list by running

```bash
gitlab-ci-verify --help
```

Some flags have a counterpart in the [config file](Config-file.md). The flag wins when it is set.

## Validating a feature branch (`--lint-ref`)

By default the CI Lint API resolves `include` entries, such as CI/CD components, against the default branch
of your project. When your pipeline includes a component pinned to the current commit, for example
`component: $CI_SERVER_FQDN/$CI_PROJECT_PATH/ci@$CI_COMMIT_SHA`, and that component only exists on your
feature branch, the validation fails or uses the stale component from the default branch.

Pass `--lint-ref` with a branch or tag to validate the pipeline in the context of the ref.
In this mode the CI Lint API runs a pipeline simulation (dry run) instead of the static check:

```bash
gitlab-ci-verify --lint-ref "$CI_COMMIT_REF_NAME"
```

### Dry run (`--lint-dry-run`)

By default `--lint-ref` makes the REST CI Lint API run a pipeline simulation (dry run). A dry run only simulates push pipelines, so configurations that only produce jobs for other
pipeline sources, for example merge request pipelines, can fail with a "no visible jobs" error.

Pass `--lint-dry-run=false` to do a static check in the context of the specified ref instead:

```bash
gitlab-ci-verify --lint-ref "$CI_COMMIT_REF_NAME" --lint-dry-run=false
```

!!! note
    The REST CI Lint API only supports the ref during a dry run. For ref-aware static validation, the verifier uses
    the GitLab GraphQL `ciLint` mutation instead. This requires a GitLab instance that supports the mutation and
    direct access to `/api/graphql` (the CI Lint API proxy currently supports REST only). If GraphQL is unavailable,
    validation fails rather than silently checking the default branch.

`--lint-dry-run` has no effect without `--lint-ref`.

## ShellCheck for the merged configuration (`--shellcheck-merged-yaml`)

By default, ShellCheck only analyzes scripts from your local files: the entry file and its local includes.
This keeps every finding mapped to a file and line you can fix.

Scripts that only exist after GitLab resolved the configuration aren't covered by that:

- jobs from CI/CD components, project, remote and template includes
- scripts with `$[[ inputs.* ]]` interpolations, which GitLab resolves

Pass `--shellcheck-merged-yaml` to also analyze the `merged_yaml` returned by the CI Lint API:

```bash
gitlab-ci-verify --shellcheck-merged-yaml
```

The flag can also be set with `shellcheck.merged_yaml` in the [config file](Config-file.md).

Scripts that are identical to a local script, and lines that are unchanged compared to the local job, are skipped,
so findings are not reported twice.

The merged YAML contains no information about where a script came from. Findings from it are therefore marked with
`merged:` in the message, and include the affected script line. They're reported for the job in your local files
if it exists there, otherwise for the entry file without a line number.

This requires the CI Lint API. When it isn't used (`--no-lint-api`, `--no-lint-api-in-ci`) or the pipeline is
invalid, only local scripts are analyzed.

## Formatting check (`--shfmt`)

Pass `--shfmt` to verify that shell scripts match the output of [shfmt](https://github.com/mvdan/sh/blob/master/cmd/shfmt/shfmt.1.snd):

```bash
gitlab-ci-verify --shfmt
```

Every script that shfmt would reformat produces a finding (`FMT-1`, severity `style`). The finding message
shows the unformatted and the formatted version of the affected lines.

The check is off by default, so existing pipelines do not get new findings until you enable it.

```bash
gitlab-ci-verify --shfmt --exclude FMT-1
```

The flag can also be set with `shfmt.enabled` in the [config file](Config-file.md).

Formatting style options live in the `shellformat` section of the [config file](Config-file.md).
Scripts with `$[[ inputs.* ]]` interpolations are not checked, because GitLab resolves those before the script runs.
