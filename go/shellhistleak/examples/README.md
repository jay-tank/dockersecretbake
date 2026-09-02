# Examples

These are illustrative history-file contents you can copy and scan
directly — `shellhistleak` needs no git repo or special setup, unlike this
workspace's `dotenvleak` (it just reads a file).

- `leaky_bash_history.txt` — a `.bash_history`-shaped file containing all
  five detected patterns: an `Authorization: Bearer` header, a
  secret-named `export`, a `postgres://` connection string with embedded
  credentials, a mysql `-p` password flag, and a `git clone` URL with an
  embedded token.
- `clean_bash_history.txt` — the same shape of file with only benign
  commands, including a bare trailing `-p` (mysql's interactive prompt
  idiom) that must NOT be flagged.

Try it:

```sh
go build -o shellhistleak .
./shellhistleak scan examples/leaky_bash_history.txt
```

Expected output (secret values redacted; run it yourself to see exact
redacted output, since it reflects the real matched text):

```
[SH001] BLOCKER: examples/leaky_bash_history.txt:9: Authorization/API-key header (redacted: ...)
[SH002] WARNING: examples/leaky_bash_history.txt:10: secret-named variable assignment (redacted: ...)
[SH001] BLOCKER: examples/leaky_bash_history.txt:11: connection-string URL with embedded credentials (redacted: ...)
[SH002] WARNING: examples/leaky_bash_history.txt:12: -p/--password flag with literal value (redacted: ...)
[SH001] BLOCKER: examples/leaky_bash_history.txt:13: git URL with embedded credentials (redacted: ...)

5 finding(s)
```

And for the clean example:

```sh
./shellhistleak scan examples/clean_bash_history.txt
```

Expected output:

```
shellhistleak: no issues found
```

For real fish (`fish_history`) and zsh-extended-format examples used in
automated testing, see `testdata/fish_history` and
`testdata/zsh_extended_mixed.zsh_history` in the package root.
