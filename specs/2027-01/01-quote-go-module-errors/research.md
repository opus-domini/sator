<!-- faber:research v8 en -->

# Research — quote Go module directory errors

- **Examined** 2027-01-01 on 4c9602b

## 1. Answer

**Where should a failed module open name the selected directory?**

Name it once in `openModule` in `internal/check`. All seven inspection commands share that entry point. The filesystem already provides a structured cause for failed operations. A regular file passed as a root currently produces a string containing the absolute path instead.

- **Limit** This is a local Linux reproduction. The set of valid file names and denied operations varies by operating system.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Use the selected name and the underlying cause
  - Wrapping an entire path error can repeat unescaped text even when the outer message quotes the directory. Keep the filesystem cause for programmatic checks and quote the supplied name once.

- REC-02 (REF-01, REF-03): **Adopt** — Validate each command and both formats
  - A correction limited to one command leaves the others exposed. Moving the correction changes ordinary error text as well. Test both successful output and failed opens through the same caller paths.

## 3. Sources

- REF-01: [Directory diagnostic evaluations](../01-trace-affected-go-packages/review.md#eval-002). The earlier comparison scope excluded changing the established commands. That experiment still demonstrated the difference for regular paths and the same unsafe failures when control characters were present.
- REF-02: `internal/safefs/safefs.go` and `internal/check/check.go` at 4c9602b. `os.Stat` and `os.OpenRoot` supply a path error. The local non-directory branch retains the name inside its text.
- REF-03: Local Linux trials on 2027-01-01 with ordinary names, terminal controls, Unicode separators, invalid UTF-8, missing roots, regular files, subpaths of files and unreadable directories. The six existing commands retained 640 earlier outputs. The separate consumer query escaped 80 failed selections in both formats.
