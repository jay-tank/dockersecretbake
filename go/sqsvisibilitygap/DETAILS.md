# Design details

## The gap

The SQS visibility-timeout / processing-time mismatch is one of the most
commonly repeated pieces of "gotcha" advice in AWS's own documentation and
in third-party SQS write-ups: if a consumer takes longer than the queue's
`VisibilityTimeout` to finish handling a message, SQS assumes the first
consumer died and redelivers the message to another consumer — resulting in
duplicate processing of the same message by two consumers simultaneously.
AWS's own guidance is "set VisibilityTimeout to at least as long as it takes
you to process a message" — advice a human has to remember to apply and
re-check every time either the queue config or the consumer code changes.

Researching adjacent open-source tools before building this (August 2026):

- **tfsec** — has SQS rules, but they are entirely about encryption at rest
  (`aws-sqs-enable-queue-encryption`) and does not have a rule that reads a
  `visibility_timeout_seconds` value and reasons about it at all, let alone
  cross-references it against anything outside the Terraform file itself.
- **checkov** — similarly, its SQS-related checks are about encryption
  (KMS-backed encryption, `sqs_managed_sse_enabled`) and dead-letter-queue /
  redrive-policy presence (`CKV_AWS_...` DLQ checks). Checkov never reads
  application source code at all — its entire model is IaC-in,
  findings-about-IaC-out. It has no notion of a "consumer" and cannot
  express a check that spans an IaC resource and a source file.
- **AWS Config managed rules** (e.g. checks for DLQ presence) — same shape
  as checkov: rules over declared *infrastructure state*, never over
  application code.
- General SQS "best practices" linters and IDE plugins — search turns up
  blog posts and re-explanations of the visibility-timeout gotcha, not a
  tool that automates checking for it.

The gap sqsvisibilitygap fills: nothing in the common IaC-scanning toolchain
(tfsec, checkov, AWS Config) reads *both* a queue's declared
`VisibilityTimeout` and the consumer application code that reads from it,
and cross-references the two. tfsec/checkov operate purely within the IaC
file; sqsvisibilitygap's entire reason to exist is spanning that boundary —
it is a static analyzer over two different artifacts (infrastructure
declaration and application source) that individually contain half of the
information needed to catch this class of bug, and are normally reviewed by
different people at different times.

## Why SV001 is a blocker and SV002 is a warning

- **SV001** is provable from the two pieces of evidence sqsvisibilitygap has
  in hand: the consumer's own code states an intended processing-time
  budget (an explicit `VisibilityTimeout` override, or a
  `context.WithTimeout` wrapping the handling logic) that is *numerically
  greater* than what the queue allows. There's no ambiguity to resolve by
  hand — the configured intent already contradicts itself.
- **SV002** is a softer signal: a low-`VisibilityTimeout` queue whose
  consumer code shows *no* processing-time signal at all is not proof of a
  bug (the consumer might reliably finish in milliseconds), only an absence
  of the evidence that would let sqsvisibilitygap confirm safety. Blocking a
  build on "we couldn't find evidence either way" would make the tool unsafe
  to adopt in CI by default; `--strict` exists for teams that want that
  higher bar.
- **A consumer with no detected signal against a queue with an
  already-generous VisibilityTimeout produces no finding at all** — this is
  deliberate. Below the 30-second threshold (SQS's own default) is the only
  case treated as suspicious in the absence of evidence; above it, "no
  evidence found" is common enough (most SDK ReceiveMessage calls in the
  wild simply don't override VisibilityTimeout at all, relying on the
  queue's default) that flagging every one would be pure noise.

## Terraform parsing: regex/line-based, not HCL

`terraform.go` does **not** use `github.com/hashicorp/hcl/v2`, in keeping
with this workspace's dependency-free convention for Go packages. Instead it
scans a `.tf` file line by line, tracking `{`/`}` brace depth to find the
extent of each `resource "aws_sqs_queue" "<name>" { ... }` block, and within
that block matches `visibility_timeout_seconds = <N>` and `name = "<literal>"`
lines against fixed regexes.

### Known limits

- **No variable/expression evaluation.** `visibility_timeout_seconds = var.timeout`
  or `visibility_timeout_seconds = local.timeout * 2` is not resolved to a
  number — only a literal integer is recognized. Such a queue is treated as
  having no declared VisibilityTimeout (internal sentinel `-1`), which
  currently means it participates in cross-referencing but never trips
  SV001/SV002 (see `crossref.go`'s `>= 0` guards).
- **No HCL interpolation, heredocs, or multi-line expressions.** Each
  attribute must appear as `key = value` on a single line to be recognized.
- **No support for `dynamic` blocks, `for_each`/`count`-generated resources,
  or modules.** A queue declared inside a Terraform module is not visible
  unless the module's own `.tf` files are scanned directly (point `--iac` at
  the module directory itself).
- **Resource label as logical name only.** The Terraform resource address
  (`aws_sqs_queue.orders`) is not reconstructed; only the resource label
  (`orders`) is used for matching, alongside the literal `name` attribute
  when present.

## CloudFormation/SAM parsing: JSON via `encoding/json`, YAML via a hand-rolled scanner

JSON CloudFormation/SAM templates are decoded with the standard library's
`encoding/json` into a minimal struct capturing `Resources.*.Type` and
`Resources.*.Properties`, then `QueueName`/`VisibilityTimeout` are pulled
out of the properties for resources typed `AWS::SQS::Queue`. This is a real,
correct JSON parse — no limits beyond what the CloudFormation intrinsic
functions imply (see below).

For YAML, sqsvisibilitygap deliberately avoids a general YAML library
(`gopkg.in/yaml.v3` was considered per the spec's explicit allowance, but
CloudFormation YAML's structure is regular enough — flat 2-space-indented
block-style mappings for `Resources`, no flow-style `{...}`/`[...]`
properties in the overwhelming majority of real templates — that a
line-based, indentation-aware scanner (`cloudformation.go`'s
`ParseCloudFormationYAML`) covers the common case without the dependency.

### Known limits (both JSON and YAML)

- **Intrinsic functions are not resolved.** A `VisibilityTimeout` or
  `QueueName` expressed via `!Ref`, `!Sub`, `!GetAtt`, `Fn::If`, or any other
  CloudFormation intrinsic function is not a literal value and is skipped —
  the queue is recorded with `VisibilityTimeout: -1` (no declared value) if
  that property can't be resolved to a plain number, or an empty
  `QueueName` if that property can't be resolved to a plain string.
- **YAML-specific**: no support for anchors/aliases (`&foo`/`*foo`),
  flow-style collections (`Properties: {QueueName: x, VisibilityTimeout: 30}`
  on one line), or CloudFormation's YAML short-form tags used as the
  *value* of `QueueName`/`VisibilityTimeout` themselves (e.g.
  `VisibilityTimeout: !Ref TimeoutParam`) — these fall under the intrinsic
  function limit above.
- **VisibilityTimeout as a numeric string** (`"VisibilityTimeout": "30"`,
  valid in CloudFormation JSON) is handled in the JSON parser but not
  specifically in the YAML scanner beyond stripping surrounding quotes,
  which covers the common case.

## Go consumer parsing: `go/ast`, not a full type-checker

`goast.go` parses each Go source file into an AST with `go/parser` and walks
each function body with `ast.Inspect` — it never imports, type-checks, or
executes the code being analyzed (`go/ast`/`go/parser` only, no
`golang.org/x/tools/go/packages` or `go/types`). This is why the AWS SDKs
are not go.mod dependencies of this project at all: recognizing
`ReceiveMessage`/`ReceiveMessageWithContext` and `context.WithTimeout` call
shapes is pure syntax matching on selector expressions
(`<x>.ReceiveMessage(...)`, `context.WithTimeout(...)`), which works
identically whether the code imports AWS SDK v1
(`github.com/aws/aws-sdk-go/service/sqs`) or v2
(`github.com/aws/aws-sdk-go-v2/service/sqs`) — the method name is the same
in both.

### What's extracted, and how

- **`VisibilityTimeout` override**: only recognized when the `ReceiveMessage`/
  `ReceiveMessageWithContext` call's argument is a composite literal (or a
  pointer to one, `&sqs.ReceiveMessageInput{...}`) appearing **inline at the
  call site**, with a `VisibilityTimeout: <literal int>` or
  `VisibilityTimeout: aws.Int64(<literal int>)`/`aws.Int32(...)` field. A
  `ReceiveMessageInput` built earlier and passed in by variable
  (`client.ReceiveMessage(ctx, input)`) is not resolved — this is a
  documented v0.1 limit, not a silent gap: such consumers appear in the
  report as "no processing-time signal detected" (feeding into SV002 logic)
  rather than being misreported as safe.
- **Queue reference**: resolved from a `QueueUrl`/`QueueURL`/`QueueName`
  field in the same composite literal, in three shapes: a direct string
  literal, a preceding `:=`/`=` assignment of a string literal to the
  variable used, or a single-argument pointer-helper call wrapping either
  (`aws.String("...")`, or any project-local helper with the same one-arg
  shape). A queue URL loaded from an environment variable, a config struct,
  or computed via string concatenation is not resolved to a literal and is
  reported as "no queue reference resolved" — sqsvisibilitygap cannot invent
  a runtime value it never sees.
- **`context.WithTimeout` budget**: recognized when its two-value return is
  assigned (`ctx, cancel := context.WithTimeout(parent, dur)`) and the
  resulting context variable is referenced again by any later call
  expression in the *same function body* — matching the spec's "used in a
  subsequent call within the same function" requirement. The duration
  itself resolves to a literal number of seconds only for the common
  `<N> * time.Second`/`time.Millisecond`/`time.Minute`/`time.Hour` shape (in
  either operand order); a duration built from a variable, a config value,
  or `time.Duration(n)` conversion is recognized as *a* budget signal (so it
  still avoids a false SV002) but its exact size is not known, and is not
  used to evaluate SV001 against (SV001 needs a comparable number).
- **Scope is one function at a time.** A `ReceiveMessage` call in one
  function and its message-handling logic in a helper function it calls are
  not connected — the analysis intentionally does not follow call graphs.

### Known false negatives

- ReceiveMessage input built via a variable, not an inline composite
  literal (see above).
- A processing-time budget expressed any other way than an explicit
  `VisibilityTimeout` field or `context.WithTimeout` — e.g. a raw
  `time.After` select, a manual deadline check, a semaphore/worker-pool
  timeout — is invisible to this tool entirely.
- A `context.WithTimeout` whose derived context is only used for a deferred
  cleanup call or not used again at all (some real code creates the
  timeout, defers `cancel()`, and never explicitly threads `ctx` through the
  handler because the handler closes over it, or is a goroutine) is treated
  as no signal, since the "used again" heuristic is what distinguishes a
  real budget from decorative code.

### Known false positives

- Any single-argument function whose name matches the "pointer-helper"
  shape (`fooWrap(x)`) is treated as unwrapping to its argument when
  resolving `QueueUrl`/`QueueName` — a helper that transforms rather than
  merely wraps a string (e.g. `sanitize("...")` returning a different
  value) would be misread as the literal argument itself.

## Cross-referencing: name/URL substring matching

`crossref.go` matches queues to consumers in two passes: first by the
queue's literal `QueueName` (Terraform's `name` attribute, CloudFormation's
`QueueName` property) appearing as a case-insensitive substring of, or
containing, the consumer's resolved queue reference; then, for queues that
didn't match that way, by the queue's *logical* resource name (Terraform
resource label, CloudFormation logical resource id) as a substring of the
reference. The two-pass order exists specifically so a queue whose literal
name happens to be a substring of another queue's logical name (e.g. a
queue named `orders` next to one literally named `orders-queue-dlq`) doesn't
steal a match that the more specific literal name should claim.

### Known limits

- **A `QueueUrl` resolved from an environment variable, secret, or config
  file at runtime cannot be cross-referenced at all** — this is the single
  biggest real-world limitation, since production code frequently injects
  queue URLs via environment/config rather than hardcoding them. Such
  consumers are reported as unmatched with "no queue reference resolved",
  never silently dropped.
- **Substring matching is permissive by design** and can produce an
  incorrect match when two unrelated queues share a common name fragment
  (e.g. `orders-queue` and `orders-queue-v2` both containing `orders-queue`)
  — review matched pairs in the report rather than trusting them blindly
  when queue names are not distinct.
- **One queue matches at most one consumer, and vice versa**, per run —
  if two consumers genuinely read from the same queue, only the
  first-encountered pairing is reported; the rest fall out as "unmatched."
  This keeps the report's pairing unambiguous rather than fanning one
  finding out across every consumer that happens to reference the same
  queue.

## Reporting "0 queue/consumer pairs matched" honestly

Per the spec, an empty cross-reference result is neither a clean pass nor an
error — it usually means the `--iac`/`--go` paths point at unrelated parts
of a codebase, or the queue-reference resolution limits above applied to
every consumer in scope. `report.go`'s `RenderText` emits this as its own
explicit line distinct from both "FINDINGS" and "CLEAN MATCHES" sections,
and it does not affect the exit code (see README's exit-code table) — a
build should not fail just because sqsvisibilitygap couldn't establish a
link, but a human reviewing CI output should be able to tell "nothing to
report" apart from "definitely safe."
