# Details

## The problem

`npm install` will, by default, execute three lifecycle scripts declared in
any installed package's `package.json`: `preinstall`, `install`, and
`postinstall`. This is a legitimate mechanism (compiling native addons via
`node-gyp`, generating platform-specific binaries, running setup checks) —
and it is also the exact mechanism behind numerous real npm supply-chain
attacks: a compromised or typosquatted package ships a malicious
`postinstall` script that runs the instant `npm install` completes, with no
further action from the victim. Recent examples include the `event-stream`
compromise, `ua-parser-js`, and the September 2025 `chalk`/`debug` ecosystem
compromise (18 packages, billions of combined weekly downloads), all of
which relied on install-time script execution.

## What data source(s) v0.1 reads, and why

**v0.1 reads the installed `node_modules/*/package.json` files on disk. It
does not parse `package-lock.json`.**

This was a deliberate choice, not an oversight. A `package-lock.json` (npm
lockfile v2/v3) records the resolved dependency graph, resolved versions,
and integrity hashes — but its representation of "does this package have an
install script" is inconsistent across npm versions:

- Some lockfile versions include a `hasInstallScript: true` boolean on a
  package's lock entry, but this is a boolean flag, not the literal script
  command — you can't see *what* the script does without going to the
  actual package.
- Not every npm version populates `hasInstallScript` reliably for every
  dependency type, and the lockfile format has changed materially between
  npm v6, v7+ (lockfile v2), and v9+ (lockfile v3).
- The lockfile describes npm's *resolved intent*, not necessarily what is
  physically present on disk right now — a lockfile can drift from an
  `node_modules/` tree that was partially installed, patched by
  `patch-package`, or otherwise modified after install.

Reading each installed package's own `package.json` directly is the ground
truth of what `npm install` would actually execute on this machine, right
now, for this tree — at the cost of requiring a real `npm install` (or
`npm ci`, `pnpm install`, etc. with an npm-compatible `node_modules` layout)
to have already happened. v0.1 requires `node_modules/` to exist and exits 2
if it doesn't, rather than trying to reconstruct dependency intent from the
lockfile alone.

A lockfile-only mode (for auditing a tree you haven't installed yet, e.g. in
a PR check before `npm install` runs) is a plausible future addition, but it
would necessarily be lower-fidelity than reading the installed tree, and is
explicitly out of scope for v0.1.

## How deep the node_modules walk goes, and why

The walker recurses into every `node_modules/` directory it finds —
including scoped `@org/pkg` namespaces and `node_modules` directories
nested inside another package's own directory (npm's deduping mechanism:
when two dependencies require incompatible versions of the same package,
npm nests the second copy inside the dependent's own `node_modules` rather
than hoisting it to the project root). There is no depth limit. Real npm
trees rarely nest more than 2-3 levels deep, but a `postinstall` script
three levels deep is exactly as executable by npm as one at the top level,
so an arbitrary depth cutoff would be a correctness bug, not a performance
optimization worth making.

## Direct vs. transitive classification

Every package found with an install script is cross-referenced by name
against the root project's own `package.json` `dependencies`,
`devDependencies`, `optionalDependencies`, and `peerDependencies`. A match
is classified **direct**; anything else is **transitive**.

This distinction matters for risk triage: a transitive dependency's install
script is lower-visibility (you likely don't even know the package exists,
let alone have reviewed it) and correspondingly higher-risk from a supply
chain perspective, which is why it gets its own rule (IS001) separate from
direct dependencies (IS002).

## Why report-only is the default, not blocking

Many install scripts are entirely legitimate — `node-gyp rebuild` for
native addon compilation is extremely common and not a signal of anything
malicious. A tool that fails the build on any install script presence would
generate so many false positives that teams would either disable it
entirely or blanket-allowlist everything, defeating the purpose. v0.1
therefore reports findings without changing the exit code by default. Two
opt-in mechanisms exist for teams that want enforcement:

- `--strict` — fail if *any* IS001/IS002 finding exists. Blunt, and likely
  too strict for most real projects with native dependencies, but available.
- `--deny-list <file>` — fail only for packages a team has explicitly
  named. This tool does **not** ship an opinionated built-in deny list of
  "known bad" packages, because such a list would go stale within weeks of
  the next supply-chain incident and would give false confidence that the
  scan is comprehensive. It isn't. Maintaining a current deny list of
  malicious packages is exactly the kind of thing that requires a live,
  continuously updated feed — which is what commercial tools provide (see
  below) and this offline CLI intentionally does not attempt.

## Honest comparison to existing tools

This is a narrow, offline, zero-dependency **presence detector**: "which of
my currently-installed dependencies even have the *capability* to run code
at install time, and are they direct or transitive." It is a first-pass
triage aid, not a security verdict on any individual script.

### `no-scripts` (existing free, open-source CLI)

A CLI already exists — [`no-scripts`](https://github.com/RandomByte/no-scripts)
— that checks npm dependencies for lifecycle scripts (including
`preuninstall`/`postuninstall`, which this tool does not track) and can run
in CI. It is the closest prior art to this project and, honestly, covers
much of the same core "does this package declare an install script" ground.
Where `npminstallscriptgap` differs:

- **Direct vs. transitive classification** — `npminstallscriptgap` cross-
  references the root `package.json` to distinguish dependencies you
  declared from ones pulled in transitively, and reports them separately
  (IS001 vs IS002). This is the main differentiator: transitive install
  scripts are the higher-risk, lower-visibility case, and separating them
  changes how a team should triage the output.
- **A deny-list mechanism with its own exit code**, independent of the
  general strict/report-only toggle.
- **Structured JSON output** intended for machine consumption (dashboards,
  further tooling), not just a CI pass/fail signal.

If you only need a yes/no "does anything have an install script" CI check,
`no-scripts` already does that and has more history behind it. Use
`npminstallscriptgap` when you specifically want the direct/transitive
split and a deny-list workflow.

### Socket.dev / Snyk (commercial, hosted)

Socket and Snyk do **substantially more** than this tool, and this section
is written to be honest about that rather than to oversell what a static,
offline CLI can do:

- **Behavioral and static analysis of the script's actual content** —
  Socket's detection engine analyzes what a package's code (including its
  install scripts) actually *does*: does it read `~/.aws/credentials`,
  open outbound network connections, spawn a shell, exfiltrate environment
  variables. `npminstallscriptgap` reads the literal command string and
  shows it to you, but does not analyze, sandbox-execute, or interpret
  what that command does. A `postinstall` that runs `node-gyp rebuild` and
  one that runs `curl ... | sh` are reported identically as "has a
  postinstall script" — the human (or downstream tool) has to read the
  command.
- **Reputation scoring and a continuously updated threat feed** — these
  platforms track known-malicious packages, typosquats, and behavioral
  anomalies across the entire npm registry, updated as new attacks are
  discovered. This tool has no such feed and no network dependency at all
  by design (see below).
- **Registry-wide monitoring** — Socket/Snyk watch new package publishes
  across the ecosystem, not just your own installed tree.

What `npminstallscriptgap` deliberately does instead: a zero-account,
zero-API-call, fully offline first pass over *your own* installed tree,
so you can see — with no signup and no data leaving your machine — exactly
which of your dependencies even have the *capability* to run arbitrary code
at install time, and whether you knew about them. It is complementary to,
not a replacement for, a behavioral scanner. Think of it as: "here's your
attack surface for this specific vector," not "here's whether any of these
scripts are malicious."

### npm's own `--ignore-scripts`

npm itself supports `npm install --ignore-scripts` as a global opt-out of
all lifecycle scripts. This is a blunt instrument: it also disables
legitimate scripts (native-addon builds via `node-gyp`, etc.), often
breaking the install entirely for packages that need compilation. It gives
you no visibility into *which* packages would have run scripts, or whether
those scripts are declared by direct or transitive dependencies —
`npminstallscriptgap` is the enumeration/triage step that would inform a
decision about whether `--ignore-scripts` (or a more targeted allowlist) is
safe to use for a given project.
