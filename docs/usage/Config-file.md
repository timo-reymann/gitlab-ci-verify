# Config File

Optional project configuration lives in `.gitlab/ci-verify.yml` relative to the project root.
The file is not required. Missing files, empty files, and unknown sections are ignored, so new tools
can add sections later.

The `shellformat` section configures the formatting check, which only runs with the [`--shfmt`](flags.md#formatting-check-shfmt) flag.

```yaml
shellformat:
  binary_next_line: true
  indent: 2
```

## `shellformat`

Formatting options for the script formatting check (finding [FMT-1](../findings/FMT-1.md)).
The keys match the shfmt option names. All options are optional, and unset options fall back to the
shfmt defaults.

| Key                 | Type    | Default | Effect                                                                                          |
|---------------------|---------|---------|-------------------------------------------------------------------------------------------------|
| `binary_next_line`  | bool    | `false` | Put binary operators, such as pipes, on the next line when a command spans multiple lines        |
| `function_next_line`| bool    | `false` | Place a function's opening brace on the next line                                               |
| `indent`            | int     | `0`     | Number of spaces for indentation, `0` uses tabs                                                 |
| `space_redirects`   | bool    | `false` | Put a space after redirection operators, for example `echo hi > out.txt`                         |
| `switch_case_indent`| bool    | `false` | Indent switch case bodies two levels deeper than the switch                                      |

Example with two-space indentation and spaced redirects:

```yaml
shellformat:
  indent: 2
  space_redirects: true
```

Scripts are always formatted as POSIX shell, because GitLab runs CI scripts with `sh`.
