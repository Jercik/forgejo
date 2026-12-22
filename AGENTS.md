This file is generated. To change it, edit the shared rules or this repository's `.agents/rules/`, then regenerate it.

# Rule: Read the Startup Files First

This repository is a fork. Read its fork documentation @FORK.md and then @README.md before taking any action. The fork documentation records what the fork changes and how it is built, released, and rebased; it wins where `README.md` or other files inherited from upstream describe upstream instead.

# Rule: Execute Commands from Arrays, Not Strings

Keep each argument in a separate array element. Quotes stored inside a string don't group words when Bash expands it.

```bash
cmd=(formatter --write --)
"${cmd[@]}" "$file"
```

Pass values as arguments, never as part of the program given to `sh -c`, `bash -c`, `eval` or `ssh host`. Even a trusted filename can contain shell syntax.

```bash
# Log both formatter output and xargs diagnostics.
find . -type f -name '*.js' -print0 | xargs -0 -r "${cmd[@]}" >> format.log 2>&1

# To log only the formatter, redirect inside a fixed shell program.
find . -type f -name '*.js' -print0 | xargs -0 -r sh -c 'exec "$@" >> format.log 2>&1' _ "${cmd[@]}"
```

`-r` prevents GNU `xargs` from running the formatter when no files match. The `_` fills `$0` so `"$@"` starts with the executable.

SSH joins remote command arguments with spaces and the remote shell parses that text again. A local array alone cannot preserve argument boundaries there. Keep the remote command fixed. If it needs a variable argument, have a remote script read the value from stdin and pass it as a quoted argument. For a command that accepts stdin directly: `printf '%s' "$value" | ssh host consume-value`.

# Rule: File Naming Matches Contents

Name the file for its primary export, operation or domain role. Split unrelated responsibilities. Avoid generic names like `utils`. Add a role suffix only when it distinguishes modules, such as a CLI and the operation it calls.

Follow toolchain requirements first, then language rules, then the repository's conventions for similar files. Use kebab-case for TypeScript and JavaScript unless the toolchain requires another name.

# Rule: Separate the Functional Core from the Imperative Shell

Keep business decisions in pure functions. If testing a decision requires a database or clock, extract a function that takes the relevant values as arguments. Keep I/O and changes to external state in the calling code (the imperative shell).

For example, the imperative shell fetches users, reads the clock and sends emails. Pure functions use the cutoff time to select expired accounts, exclude free trials and compose the messages.

# Rule: Parse, Don't Validate

Parse external input at the boundary. Return a domain type that preserves what the parser established rather than a boolean that leaves callers to check again.

For example, make `placeOrder` accept a `PositiveQuantity` instead of an unchecked number.

# Rule: Follow Upstream Conventions in Upstream Code

This repository is a fork: its `FORK.md` names the upstream project it tracks. Files in upstream's tree — files that exist upstream and new files you add to its packages — follow upstream's conventions over this file's code, documentation, and container rules: file names, comments, documentation, error handling, module and type structure, test shape, changelog entries, base images, image users, and account creation. That keeps fork changes rebasing cleanly onto upstream. Rules about how you work, such as startup reads, verification, and tool usage, still apply everywhere. Files only the fork needs — its own tooling, CI, and documentation — follow this file's rules.

Submit nothing upstream, neither pull requests nor issues, unless the user asks and the fork's documentation does not forbid it.

# Rule: Keep Routine Runs Off External Hosts

With warm caches, routine runs must survive an hour without third-party hosts.

When changing, debugging or reviewing how builds, CI, hooks, releases or scheduled jobs get their inputs:

- Call the Skill tool with `routine-run-dependencies`.
- If the repository is on `code.j4k.dev`, also call the Skill tool with `forgejo` for mirror and registry rules.

Without a Skill tool, read those skills directly.

# Rule: No Changelogs in Your Own Code

Create no changelog or release-notes files (`CHANGELOG.md`, `RELEASE_NOTES.md`, `.changeset/`, `changelog.d/`) and write no changelog entries: the commit message and pull request description carry the history of a change.

When you find an existing one in the repository's own code, move any standing facts it still carries into the package's current documentation in present tense, then delete it. Standing facts are things like upgrade order or rollback limits for versions still in use.

Forks of upstream projects and vendored third-party code keep upstream's convention.

# Rule: Apply the Test Guidelines

When deciding what to test, writing or reviewing tests, or fixing a bug even without test changes:
Call the Skill tool with `test-guidelines`.
If that tool isn't available, load the skill directly.

# Rule: Use `repoq` for Queries and PR Creation, Git and Forge CLIs for Other Changes

Use `repoq` for repository queries instead of parsing Git or forge CLI output. Prefer `--json` where supported. Check `repoq <command> --help` for the command's inputs and limitations.

Open pull requests with `repoq pr create`. Supply the body with `--body-file <path>` or use `--body-file -` for stdin. Whenever a heredoc supplies the body, even through a file, quote the delimiter (`<<'EOF'`) to prevent shell expansion.

Use Git for commits, pushes and local merges. For other forge changes, including merging pull requests and editing issues or releases, use `gh` for GitHub or `fgj` for Forgejo. With `fgj pr merge`, pass `--merge-method squash` unless the repository requires another method. Omitting the flag requests a merge commit.

If `repoq` is missing, report that instead of installing it or using `npx`.
