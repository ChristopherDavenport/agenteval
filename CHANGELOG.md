# Changelog

All user-visible changes to this library. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project
uses [Semantic Versioning](https://semver.org/); before v1.0.0 minor
versions may break the API.

## v0.0.23 - 2026-12-28

- **Breaking.** The module requires Go 1.26 (was 1.25), as openresponses
  does from v0.0.28. A module that requires this one has to declare Go 1.26
  too.
- Dependencies: agentsession v0.0.50, up from v0.0.49; agenttool v0.0.52, up
  from v0.0.51; agentturn and agentturn/session v0.0.68, up from v0.0.66;
  openresponses v0.0.28, up from v0.0.27.

## v0.0.22 - 2026-12-27

### Added

- A strict replay that diverges at a fold holding an event says that the
  recording is of agentturn v0.0.65 or before, when it is. Until then a
  fold's request held each event's frame in the event's place, and its
  recorded hash is of that; a fold now holds the event itself, so no replay
  matches such a recording past that point. It is certain where the frames in
  the events' places give the recorded hash, and "most likely" where they do
  not and no request of the compaction's summary is recorded.
- A strict replay checks a fold whose own hash is missing, as in a redacted
  session, against the hash of the request its compaction records (format
  0.28). A placeholder a redaction left in a hash's place, of a fold, a failed
  fold or a blocked call, is no hash: the call is unverifiable, not diverged.

### Changed

- Dependencies: agentsession v0.0.49, up from v0.0.45, so a run is recorded in
  format 0.28, which a reader of 0.27 refuses; agentturn and its `session`
  module v0.0.66, up from v0.0.49; and openresponses
  v0.0.27, up from v0.0.23. `harbor` and `cmd/agenteval` require the same. A
  recorded fold also holds the request of its summary, which
  `Session.Verify` checks.

## v0.0.21 - 2026-12-10

### Changed

- Dependencies: agentsession v0.0.45, up from v0.0.43, so a run is
  recorded in format 0.24, which a reader of 0.22 refuses; agenttool
  v0.0.36, up from v0.0.34; agentturn and its `session` module v0.0.49,
  up from v0.0.46. `harbor` and `cmd/agenteval` require the same
  versions. With agentsession v0.0.45 a run's `Delegated` counts a
  subsession that has a base, a fork of its parent's conversation, for
  the model calls it wrote and not for the prefix it inherited, as
  `agentsession.DelegatedWork` now does; a subsession with no base is
  counted as before.

## v0.0.20 - 2026-12-06

### Added

- Prompt-length tiers in a price table: `Rates.Above`, a list of
  `price.Tier`, read from `above` in the table's JSON, each a
  `prompt_tokens` and its own `input`, `cached`, `output`,
  `cache_write` and `cache_write_by_ttl`, for a provider that charges
  more for a long prompt, as Anthropic does for Claude Haiku 5.5 over
  100,000 tokens. A call whose prompt, its whole `input_tokens` with
  cache reads and writes, is over a tier's `prompt_tokens` is priced
  entirely at the highest such tier's rates; at or under every tier, at
  the model's own. `Parse` refuses tiers not in strictly increasing
  order of a positive `prompt_tokens`, a negative rate in a tier, and a
  tier with an `above` of its own. A table with tiers is not linear
  over summed usage, so each model call must be priced alone; a table
  without tiers prices as before.

### Changed

- Dependencies: agenttool v0.0.34, up from v0.0.32; agentturn and its
  `session` module v0.0.46, up from v0.0.45; openresponses v0.0.23, up
  from v0.0.22. `harbor` and `cmd/agenteval` require the same versions.

## v0.0.19 - 2026-12-05

### Changed

- Dependencies: agenttool v0.0.32, up from v0.0.30; agentturn and its
  `session` module v0.0.45, up from v0.0.40; openresponses v0.0.22, up
  from v0.0.21. `harbor` and `cmd/agenteval` require the same versions.

## v0.0.18 - 2026-11-26

### Added

- `Snapshot.Path`, the checkout a snapshot is of, as a run's `env`
  entry names it in `checkouts` (agentsession format 0.22): relative to
  the working directory, or absolute. No `Path`, or `.`, is the tree at
  the working directory, which every snapshot written before reads as;
  `.` is kept as empty.
- `Runner.CheckoutSnapshot`, an optional hook called once for each
  checkout the last `env` entry on the run's path that carries
  `checkouts` lists, `.` left to `Snapshot`, with the checkout as
  recorded: its path, repository, revision, branch and upstream. The
  runner sets each snapshot's `Path` from the checkout, keeps it on the
  new `Result.CheckoutSnapshots` and appends it to the session as its
  own `agenteval:snapshot` entry, after the cwd one. A hook's error is
  that snapshot's `Error`, never `Result.Err`. A run whose `env`
  entries list no checkouts calls it never.
- `Result.CheckoutSnapshots` and `Member.CheckoutSnapshots`, one
  snapshot per checkout by `Path`, beside `Snapshot`, which stays the
  tree at the working directory. `ResultAt` and the stored members a
  group judge reads take the last snapshot of each `Path` back, in the
  order each was first written, each checked against its digest.
- `CheckoutSnapshotsFrom(ctx)`, the checkout snapshots of the run a
  judge is judging.
- A harness that runs the agent itself writes one `NewSnapshot` per
  checkout with `Path` set.

### Changed

- `WithoutSnapshotData` leaves the bytes of the checkout snapshots out
  too, with `Omitted` counting them.
- The manifest `env` entry the runner writes before a run repeats the
  checkouts in force at the session's leaf, as it repeats the
  workspace, the directory, the VCS state and the tools, since an `env`
  entry is a whole snapshot.

### Dependencies

- agentsession v0.0.39 to v0.0.42, in the root module, `harbor` and
  `cmd/agenteval`. agentsession v0.0.42 is format 0.22, so the runner
  records `agentsession/0.22`, appending an outcome raises a session it
  judges to 0.22, and agentsession v0.0.41 and earlier refuse those
  files. The fixtures under `testdata/sessions` are re-recorded at
  0.22; apart from hashes and random IDs they are unchanged.

## v0.0.17 - 2026-11-15

### Added

- The command's `import`, `report` and `compare` take
  `-no-snapshot-data`, which writes each run's workspace snapshot
  without its bytes, through `Report.WriteJSON` and
  `Comparison.WriteJSON` with `WithoutSnapshotData()`: `Base`, `Size`,
  `Digest` and `Error` stay and `Omitted` counts the bytes left out,
  which the session still holds. `compare` reads its runs from the
  stores, so two reports written with the flag compare as two full ones
  do. The three commands now write every report and comparison through
  `WriteJSON`, flag or not, in the same indented form with a trailing
  newline; `export` is unchanged. Only `cmd/agenteval` changes. (#81)

### Changed

- Documentation: dax v0.0.37 and later name the header members that
  identify a run `dax:<name>` (`dax:workspace`, `dax:executor`,
  `dax:box`, `dax:servers_workspace`, `dax:servers_workspaces`,
  `dax:origin`), a form a comparison does not read, so comparing their
  runs needs no ignore list; the `-ignore-header` list v0.0.16's notes
  give is for runs dax v0.0.36 recorded. `ConfigDiff.Header`,
  `IgnoreHeader`, the flag's help and the README say that a member of
  the `<slug>:<name>` form is not compared: the form agentsession#299
  gives such members in RFC 0001's Header. No code changes.

### Dependencies

- openresponses v0.0.20 to v0.0.21, in the root module and
  `cmd/agenteval`, and in `harbor`, which builds against the root's
  tree. No API of this module changes with it.

## v0.0.16 - 2026-11-15

### Added

- `Result.Cause`, what stopped the run when `Reason` is `stopped`: a
  content filter's refusal, an answer cut at the output limit, a guard,
  the turn limit, the stop hook or a terminating tool. The runner sets
  it from the run's end, and `ResultAt` and `JudgeGroups` read it back.
- `Snapshot.Size`, the size in bytes of the workspace state the product
  read, for a snapshot that keeps less than it read. (#79)
- `ConfigDiff.Header` and `ConfigDiff.HeaderChanged`: a comparison
  compares the harness settings a session records beside its config
  entries, as agentsession RFC 0001 (Header, v0.0.39) asks of a reader
  comparing configurations. A header member named `<slug>.<name>`,
  such as dax's `dax.context`, is compared by name as a JSON value,
  with nil for a side that lacks it, and a change to one during the run,
  a `custom` entry whose `ns` is the slug and whose data holds the new
  value under the member's name, is compared as the values each side's
  path set, in order. Two runs that differ only in a compaction budget
  no longer compare as one configuration. `IgnoreHeader`, a
  `ReadOption` that `Compare` now also takes, leaves out members that
  are a run's identity, such as `dax.workspace`; the command's
  `compare` takes it as `-ignore-header`. (#69)
- `WithoutSnapshotData`, a `WriteOption` that `Report.WriteJSON` and
  `Comparison.WriteJSON` now take: each result's snapshot is written
  without its bytes, keeping `Base`, `Size`, `Digest` and `Error`,
  and the new `Snapshot.Omitted` set to the bytes left out: a field of
  its own, not `Size`, so a reader tells bytes the report left out,
  which the session holds, from bytes the product never kept. The session
  still holds them and `ResultAt` reads them back; the results in
  memory are not changed. Storing the bytes as a sidecar blob, the
  other half of #75, waits on agentsession#294. (#75)

### Changed

- Breaking: `Report.WriteJSON` and `Comparison.WriteJSON` take
  `...WriteOption`, and `Compare` takes `...ReadOption`. A call
  compiles as before; an interface declaring `WriteJSON(io.Writer)
  error`, or a function value of the old type, no longer matches.
  (#75, #69)
- A comparison of sessions that write header members in the
  `<slug>.<name>` form now reports them, dax's included (#69). dax
  v0.0.36 writes its run identity and placement in that form too, not
  only its settings: `dax.workspace`, `dax.executor`, `dax.box`,
  `dax.servers_workspace`, `dax.servers_workspaces` and `dax.origin`,
  which differ from run to run whatever the configuration, so two dax
  runs that differ only in the model no longer compare as uniform.
  Until dax renames them, a caller comparing dax runs passes
  `-ignore-header
  dax.workspace,dax.executor,dax.box,dax.servers_workspace,dax.servers_workspaces,dax.origin`
  (or `IgnoreHeader` with the same names). `dax.context` and
  `dax.profile`, a bare run's left-out context, shape the requests and
  stay compared; `dax.context` also records where its budget and window
  came from, so the same budget set by a flag and by the config file
  reads as a difference.
- A snapshot whose `Error` is set keeps its `Base` and `Size`, on the
  result, in the session and read back by `ResultAt`; only `Data` and
  `Digest` are dropped, where the error alone was kept. A product that
  records a change over its bound, as dax does, keeps what it applies
  to and how large it was. A hook's returned error is still the
  snapshot's `Error` alone, and the digest check still skips a
  snapshot with an error. (#79)

### Fixed

- `ResultAt` and `JudgeGroups` read a run's end back as the loop ended
  it. agentturn's recorder writes a stop as `stopped`, `done` or
  `aborted` with the cause as its ref, and a host's abort as
  `interrupted`, so a stored result read a guard's stop, and from
  agentturn v0.0.40 a content filter's or the output limit's, as
  `aborted` where the run it was read from said `stopped`, and an
  abort as `interrupted`, which is no reason of the loop's.
- `judge.Rubric` gives no verdict, `ErrNoVerdict` naming the cause,
  when the provider's content filter refused the judge's response or
  its output limit cut it, even where the text parses as a verdict,
  and when the stop hook or the turn limit stopped the run after such
  a response (`RunEnd.Incomplete` set).

- `make guard-test` runs its go calls with `GOTOOLCHAIN=local`. Each
  case has a module cache of its own and a file proxy, so a
  `GOTOOLCHAIN` naming a release other than the go on `PATH` failed
  every case that runs go, fetching the toolchain from that proxy. A
  failed case now prints the output of the script it ran under its
  `FAIL` line.

### Dependencies

- agentsession v0.0.37 to v0.0.39, agenttool v0.0.29 to v0.0.30,
  agentturn and its `session` module v0.0.37 to v0.0.40, and
  openresponses v0.0.18 to v0.0.20, in the root module, `harbor` and
  `cmd/agenteval`. agentsession v0.0.38 is format 0.21, so the runner
  records `agentsession/0.21`, appending an outcome raises a session it
  judges to 0.21, and agentsession v0.0.37 and earlier refuse those
  files. The fixtures under `testdata/sessions` are re-recorded in that
  format; apart from their hashes and their random run and call IDs,
  they are unchanged. agentturn v0.0.40 ends a run the provider's
  content filter refused, or whose answer its output limit cut,
  `stopped` with `StopContentFilter` or `StopMaxOutputTokens`, and
  records it `aborted` with the cause as ref; the two fixes above
  carry that through.

## v0.0.15 - 2026-11-08

### Fixed

- `harbor`: a trial whose agent appended an `agenteval:snapshot` entry
  after its run, as dax's `-p` does (dax#191), was scored at the
  snapshot: the run's target was the last entry that is not an outcome.
  It is now the last that is neither an outcome nor a snapshot, so the
  scores target the run's end and `ResultAt` reads the snapshot as the
  run's.

## v0.0.14 - 2026-11-08

### Added

- `Runner.Snapshot` keeps the workspace a run left, so a run can be
  judged again, or read by a person, once its workspace is gone. A
  session records what each tool call was sent, not what it did to the
  files, and replay serves recorded outputs, so neither rebuilds the
  tree. The hook, `func(ctx, Task) (Snapshot, error)`, is called once
  per run when the run has ended, failed or not, and before its judges.
  The library does not read the workspace: the product's hook does,
  through the workspace the run's tools used, such as `git add -A -N .
  && git diff --binary <base>` for a git tree (`ExampleRunner_snapshot`).
  The `Snapshot` holds the bytes, their SHA-256 digest, which the runner
  sets, and a free-form `Base` the hook names. It is kept on
  `Result.Snapshot` and in the run's session as an `agenteval:snapshot`
  custom entry (`SnapshotNS`, `SnapshotRecord`) after the run's last
  entry, naming the run by its target, task and sample as an outcome
  does. A hook's error is kept as the snapshot's `Error` alone, in the
  session too, and a failure to append the entry as `Error` "record:
  …" on the result; neither reaches `Result.Err`, which says the run
  itself failed, so the run is judged and counted as it would have
  been. Without a hook nothing changes. (#73)
- `ResultAt` reads the snapshot back, and reports one whose bytes do
  not hash to its digest on the snapshot's `Error`, not on `Err`. `NewSnapshot` and `ReadSnapshot`
  write and read the entry for a harness that runs the agent itself and
  writes its scores with `NewOutcome`. (#73)
- A judge reads the run's snapshot with `SnapshotFrom(ctx)`; the runner
  calls each judge with a context carrying it. A group judge reads each
  member's on `Member.Snapshot`, in a run and in `JudgeGroups`. (#73)

## v0.0.13 - 2026-11-04

### Changed

- `go install github.com/ChristopherDavenport/agenteval/cmd/agenteval@vX.Y.Z`
  works. `cmd/agenteval`'s go.mod carried the replaces that build it
  against the tree, which `go install pkg@version` refuses, so no
  released version of the command could be installed. A release is now
  two steps: `make release` tags the root and `harbor` alone, and `make
  release-command`, once the proxy serves them, tags
  `cmd/agenteval/vX.Y.Z` from a commit whose go.mod holds no replace and
  was tidied against the proxy, then points the tree at itself again.
  The release guard refuses a command tag holding a replace or requiring
  a module the proxy does not serve, and the release workflow runs `go
  install` on each command tag.

### Dependencies

- agentsession v0.0.34 to v0.0.37, agenttool v0.0.28 to v0.0.29, and
  agentturn and its `session` module v0.0.35 to v0.0.37, in the root
  module, `harbor` and `cmd/agenteval`; openresponses stays at v0.0.18.
  agentsession v0.0.37 is format 0.20, so the runner records
  `agentsession/0.20`, appending an outcome raises a session it judges
  to 0.20, and agentsession v0.0.36 and earlier refuse those files. The
  fixtures under `testdata/sessions` are re-recorded in that format;
  apart from their hashes, their random run and call IDs, the
  encrypted content built from those IDs and a `latency_ms` the
  recorder measured on one response each, they are unchanged.

## v0.0.12 - 2026-11-03

### Fixed

- A comparison takes no hold on the sessions it reads. `Compare` read
  each run's first call through `Store.Open`, which on jsonl and cas
  takes the session's lock and on RFC 0003's client a writer lease,
  kept until the store closed. It now reads through
  `agentsession.Reader`, and a store that can only `Open` is let go of
  afterwards through `agentsession.Releaser`, as every other read of
  this package (`JudgeGroups`) now is too. (#64)
- `Result.Usage` and `CostUSD` count every `custom` entry whose data
  carries a `usage`, whatever its namespace, as RFC 0001 (`custom`)
  defines a record of paid calls and the exported document counts it.
  They counted only `agentturn:compaction_failed`, so a call a model
  guard refused after the provider billed it, which agentturn v0.0.35
  records as `agentturn:model_blocked` with its usage, and a product's
  own paid record, were left out of the report and not of the
  document. The path is read with `agentsession.ModelCalls`, the
  reader the export uses, so the two cannot drift again. (#58)

- `FromSession` takes as prompts only the inputs that started the
  path's runs, as RFC 0001 (`run`, since format 0.17) defines them and
  `agentsession.PathInputs` reads them: per run whose source is
  `input`, the user messages before its first response. It took every
  user message no response produced, so a resume's note, a steer or a
  delivery drained mid-run, an item copied from another session's
  conversation (`copied_from`, a child opened with its parent's), a
  peer's late report (`from_link`) and a message composed from an
  instruction layer were each sent again as a turn of their own, and a
  strict replay of the task diverged. Each is now named in
  `Task.Meta[LeftOutMeta]` as `kind=entry`, and a path with no run
  entries, whose turns are split at responses, is marked
  `Meta[InputsMeta] = InputsByResponses`. (#57)

- `price` prices a write to the provider's prompt cache at the write
  rate, as openresponses docs/extensions.md section 5 asks of a price
  table that has one: `Rates.CacheWrite`, and `Rates.CacheWriteByTTL`
  per TTL as the usage keys its split (`"5m"`, `"1h"`), written
  `cache_write` and `cache_write_by_ttl` in the table's JSON. The
  writes, `openresponses-experimental.cache_write_tokens` or
  OpenRouter's unprefixed count, come out of the uncached prompt;
  each TTL of a split is priced at its own rate, else at
  `cache_write`, else at `input`. Every write was priced as plain
  input, so a Claude session writing its one-hour cache cost about
  38% more than its `cost_usd` said. A table without a write rate
  prices as before. `Result.Usage` sums the write count. (#68)
  **Breaking:** `Rates` holds a map, so it is no longer comparable
  with `==`.

- Replay after the format 0.14 to 0.17 bump (#70). A fold's own call
  is told from a turn's by `compact.IsFold` on the call's context, the
  mark agentturn v0.0.35 puts there (agentturn RFC 0001, The request,
  step 2), and no longer by a request with no tools and no
  instructions: a fold whose request carries either is served, and a
  turn sent bare where the recording folded is a divergence.
  `Model.CreateStream` now reads its context. A call a guard refused,
  `agentturn:model_blocked`, is a step: served again as the guard's
  refusal, with the usage the provider billed, when the replayed run
  sends it, and passed over when the replayed guard refuses it first,
  as a `BeforeModelCall` guard does; a run with a model guard's
  refusal did not replay. A refusal the provider did not bill is taken
  as a `BeforeModelCall` guard's, which never reached the model: a
  strict replay that sends its request diverges rather than serve it. `replay.Tools` serves an output marked
  `failed` as the tool's failure, so the replayed record keeps the
  mark: as the error whose text the loop writes back as the recorded
  output, and under `Strict` a failed output in another form is
  refused with `ErrUnverifiable`. It no longer indexes a call or an
  output carrying `copied_from`, another session's, so a child's own
  call is not served its parent's output.
- A sidecar session (format 0.16) replays and becomes a task. Its items
  name media by `sidecar:` references, which no provider can fetch.
  `replay.WithBlobs` names the session's blob reader: what the model
  and the tools serve is resolved to data URLs, and each request is
  hashed with the session's media named by their references, the
  form the recorder hashed, so a strict replay verifies. `NewModel`
  refuses a sidecar session naming blobs without it, with
  `session.ErrNoBlobReader`, and so does `FromSession`, where it
  handed out references; `FromSessionMedia` resolves the prompts.
  (#70)

- `harbor`'s task fixture is one Harbor accepts, shaped as a
  Terminal-Bench 2.0 task: `version`, `docker_image`, `memory` and
  `storage` as sizes, and `network_mode = "no-network"`. It set
  `environment.dockerfile` and `network_mode = "none"`, which Harbor
  refuses, and was the only guide a product had to the keys. `Load`'s
  documentation and the README list the `Setup` keys a runner reads
  for the environment, the agent and the verifier, against Harbor's
  own schema. (#67)

### Changed

- **Breaking:** a fold's call at a step where the recording made a
  model call is a divergence in every mode, as `Model.Compact` at such
  a step already was; a lenient model served the response there as the
  summary. (#70)
- **Breaking:** `FromSession` and `FromSessionAt` refuse a sidecar
  session whose prompts name media by `sidecar:` references, with
  `session.ErrNoBlobReader`, where they handed the references out for
  a provider to refuse; `FromSessionMedia` resolves them. (#70)
- `Result.CostUSD` includes the work the run delegated to subagents,
  as RFC 0001 (`link`, since format 0.17) counts it and the exported
  document's `total_cost_usd` does: each session a `subsession` link
  on the path names, once, over its paths to the leaf each link
  counts, its own children included, each call priced at the model in
  force in the child, read with `agentsession.DelegatedWork` from the
  runner's store. It was the path's alone, so a run that delegated
  most of its work read as cheap. `Usage` and `ModelCalls` stay the
  path's own, as the document's token totals and `total_steps` do.
  A run whose path is priced and whose child is not now has a
  `cost_usd`, without that child. (#56)

### Added

- `Result.Subagents` (`Delegated`, `UnreadSession`): the delegated
  sessions counted, their usage, model calls and cost, those counted
  at a resume leaf because no output named one, with that leaf
  (`DelegatedLeaf`), and those that could not be read, by kind
  (`UnreadNotFound`, `UnreadElsewhere`, `UnreadFailed`), or priced,
  which are named and left out of the cost rather than guessed at.
  Nil for a run that delegated nothing. (#56)
- `harbor.ImportJob` reads a finished Harbor job back: each trial's
  `verifier_result.rewards` is written onto the agent's top-level
  session in the trial's store as outcomes of kind `test`, labelled
  `harbor/<reward key>` and targeting the run's last entry, and the
  job is returned as a `Report`. An errored trial with no reward is
  recorded as Harbor's 0, with no `pass`, and the exception in the
  details' new
  `error` (`OutcomeDetails.Error`), and is unjudged in the report. An
  import writes an outcome the session holds only once. A task the
  job ran more than once has its trials numbered as samples, from 1 in
  trial order. `ReadOutcome`
  and `ResultAt` read `test` outcomes beside `eval` ones, and leave a
  score carrying `error` out, on `Err`. The README says why `test` and
  how errored trials are recorded. (#66)
- `cmd/agenteval`, a nested module holding the command: `import` writes
  a Harbor job's rewards onto its trials' sessions and prints the job
  as a report, `report` reports stored runs named by ref or by
  `SESSION[@ENTRY]`, `compare` compares two reports, each read again
  from its store or its Harbor job, and `export` writes a stored run
  as ATIF. Running tasks stays with Harbor or the product. (#65)
- `ResultAt` reads a stored run back as a `Result`, with no model or
  judge called: the task and sample from its task record, the scores
  from the outcomes targeting the entry, the end, the runs, and usage
  and cost read as the runner reads them (`WithCost` prices it).
  `CompareReports` compares two reports' results without running
  anything, each result read again from the store its side's resolver
  gives it (`OneStore`, or `harbor.Resolver` for an imported job whose
  trials each have a store), so a candidate is
  compared against a baseline a ref pins, or against a report read
  from a file. A session with no task record, as Harbor's are, takes
  the task and sample its report names. `Compare` is now two runs
  followed by the same pairing. (#59)
- `replay.WithBlobs`, `replay.ResolveMedia`, `replay.KindBlocked` and
  `FromSessionMedia`. (#70)
- `Task.Turns` and `Task.Runs`: a run that took several inputs at
  once, as `Agent.Prompt` with more than one item does, is one run of
  the task. `FromSession` sets `Turns` for a session holding such a
  run, which it split into a run per message, and the runner sends
  each run's items in one prompt. (#57)
- `LeftOutMeta`, `InputsMeta` and `InputsByResponses`, the `Task.Meta`
  keys `FromSession` writes for the user messages it leaves out. (#57)
- `Result.ModelCalls`: how many model calls the run's path paid for,
  each response's and each paid record's `attempts` among them, which
  is the exported document's `total_steps`. (#58)

### Dependencies

- agentsession v0.0.27 to v0.0.34, agenttool v0.0.23 to v0.0.28,
  agentturn and its `session` module v0.0.30 to v0.0.35, and
  openresponses v0.0.15 to v0.0.18, in the root module and in
  `harbor`. agentsession v0.0.34 is format 0.17, so the runner records
  `agentsession/0.17`, appending an outcome raises a session it judges
  to 0.17, and agentsession v0.0.33 and earlier refuse those files.
  The fixtures under `testdata/sessions` are re-recorded in that
  format. Since format 0.14 a workspace's `host` and `instance` are
  fields of `agentsession.Workspace`, no longer among its unknown
  members, so strict replay's substitution error, which names the
  members that differ when kind and ref agree, reads them there.
  openresponses v0.0.18 keeps members it does not define in an `Extra`
  map on `reasoning`, `usage` and their kin, which makes them no longer
  comparable with `==`; `DiffSettings` compares the reasoning settings
  by their JSON, so a member such as an effort extension that differs
  is a difference. What the new formats change in how this module
  reads a session is under Fixed and Changed. From agentsession
  v0.0.28 a redacted session hashes independently: a redactor gives each redacted response
  the `request_hash` of the request the redacted session rebuilds for
  it, so readers verify and replay it with no exception for redacted
  entries. Strict replay, which has none, replays a redacted session
  made under that rule as any other, and a `request_hash` mismatch on
  a redacted response is a divergence like any other. This answers
  #61; `Compare`'s first-call hashes need no exception either, since a
  redacted run's is the hash of its own request.

## v0.0.11 - 2026-10-18

### Dependencies

- agentsession v0.0.20 to v0.0.27, agenttool v0.0.15 to v0.0.23,
  agentturn and its `session` module v0.0.16 to v0.0.30, and
  openresponses v0.0.14 to v0.0.15, in the root module and in
  `harbor`. No API of this module changes with them. agentsession
  v0.0.27 is format 0.13, so the runner records `agentsession/0.13`,
  appending an outcome raises a session it judges to 0.13, and
  agentsession v0.0.26 and earlier refuse those files. 0.13 defines
  redacted sessions: `Render`, and so the rubric judge, now shows the
  judge model the `redacted` and `redacted_entries` members that
  ATIF steps of a redacted session carry, and the root's
  `redacted_from`. The fixtures under `testdata/sessions` are
  re-recorded in that format; they now carry agentturn's
  `latency_ms` on responses and `prefix_hash` on failed folds.
  agentturn v0.0.30 (from v0.0.29) clears an entry's `redacted`
  member when the recorder copies an entry it read (a callee link
  copied onto another branch, the env a child is written with), so a
  redacted session it resumes takes its run as native entries.

## v0.0.10 - 2026-10-02

### Added

- `judged_by` links. For every score whose judge ran in a session of
  its own, a rubric judge say, the runner writes a link of that relation
  into the judged session, naming the judge's session and the target the
  outcome names, as RFC 0001 0.11 defines it, for a score of `Run`
  and of `JudgeGroups` alike. `Session.Judges` lists a run's judges; the
  `parent_session` of a judge's session says no more than a subagent's
  and a fork's do. A deterministic judge has no session and writes no
  link. A link that cannot be written is an error on the result of a
  score that stands. (agentsession#145)

- `replay.From(entryID)` and `replay.AfterBase()`. `From` serves only
  the steps after the named entry on the path, for `NewModel` and
  `Tools` alike; `AfterBase` is `From` over the session header's
  `Base`. The settings still accumulate from the whole path, as do the
  substitution and repeated-call-ID checks; a strict model counts the
  unhashed responses it refuses among the steps served. A task forked
  through `Runner.Header` replays through the runner with the same
  `Header` under `AfterBase`, since the runner seeds the fork's agent
  at the base and the agent never sends the base's requests; without
  it the model served the base's first response against the fork's
  first request and diverged at step 1. `NewModel` refuses an entry
  not on the path and `AfterBase` on a session with no base; `Tools`
  then serves no recorded output. (#45)

- `Summary.Unjudged`, the results a judge did not score, so `Count`
  plus `Unjudged` is the number of results and a reader can tell 1 of
  1 from 1 of 2, or compute Harbor's mean, which counts a trial with
  no reward as 0. `Compare` marks a pair whose side was not judged on
  `Pair.Unjudged` (`UnjudgedA`, `UnjudgedB`, `UnjudgedBoth`), counts
  it on `Comparison.Unjudged` and leaves it out of `ByJudge`, which
  covers the pairs both sides answered. Under #39's default a
  configuration that crashed on a task compared as the equal of one
  that answered it. An evaluation where a crash counts as a failure
  sets `JudgeFailedRuns` on both runners. (#44)

- `Runner.JudgeGroups(ctx, suite)`, the group step over sessions
  already in the store: per task and sample, the latest session the
  runner's judges scored whose run ended, judged together once every
  sample has one and recorded as `Run` records a group. A group with a
  sample still missing is reported, not left out: its members carry the
  missing samples on `Err`, and a task with none is one result carrying
  the error; a group every group judge has scored is left out, so a
  second call writes nothing, and a judge some member lacks, because
  that sample was run again, is run over the whole group and appended
  on every member. With it a task
  whose `Meta["sample"]` is set while `Samples` is above one is no
  longer refused: it runs that sample alone, numbered as it says, and
  without a group step, so a killed batch is resumed by rerunning the
  samples that did not finish and then calling `JudgeGroups`. (#51)

### Changed

- Requires agentsession v0.0.20, agenttool v0.0.15, openresponses
  v0.0.14 and agentturn and its `session` module v0.0.16. agentsession
  v0.0.20 is format 0.11, which defines the `judged_by` link above;
  under agentturn v0.0.16 a run that switches model writes the omit
  setting and hashes every later response, so a strict replay of it
  needs no `AllowUnhashed`.

- A sampling runner names each sample's session `task#n`
  (`SampleName`), where every sample was named by the task ID alone, so
  a store listing with names tells the samples of a task apart. The
  name is the `info` entry's and reaches every reader of it, a store
  listing or an exported document's name included; a runner that does
  not sample names the session by the task alone, as before. (#51)

- `Result.Usage` and `CostUSD` and the exported document's totals now
  agree for a run with a failed fold: agentsession v0.0.20's exporter
  counts a custom entry whose data carries `usage`, which a failed
  fold's summary calls are, where v0.0.9 documented that the document
  left them out. The runner's own sum is unchanged. (agentsession#184)

### Fixed

- A strict replay serves a model output the filter kept from the
  model, which agentturn v0.0.15 records as a custom entry in the
  namespace of its type marked with `session.ResponseIDMember`, in its
  place among the response's items; `Tools` indexes a marked function
  call or output the same way. The output walk took item entries
  alone, so a replayed response was short of such an item, a text-call
  parser's raw item say, and nothing said so, since the filter keeps
  it out of every request. The entry is decoded by agentturn
  v0.0.16's `session.MarkedItem`, the rule its `Transcript` applies,
  which replay calls. (#50)

- A recorded failure of the shape `<Op> "<url>": <rest>`, which
  net/http's client gives every error it returns, is served with a
  `*url.Error` as its `Cause`, wrapping the error the rest names or,
  when it names none, a `net.Error` whose `Timeout` reports whether the
  rest says timeout. net/http's response-header and TLS-handshake
  timeouts, unexported `net.Error`s named only by their text, were
  served as a bare 503 with no `Cause`, and a transport-only
  `Retryable` that retried them live declined the replay. (#47)

- A divergence at a local fold the replay did not make names its
  cause rather than always `compact.WithMinFold(0)`: after a fold that
  failed on a summary with no text, it says the recording's turn
  failed there, that agentturn v0.0.15 sends the transcript unfolded
  instead, and that such a recording does not replay strictly past
  that point; at a fold the recording asked for again about a prefix
  whose fold had failed, as a host that restarted without
  `session.CompactOptions` does, it says `compact.NewLocal` backs off
  from it and names `compact.WithBackOff(false)`, agentturn v0.0.16's
  option that turns the back-off off, with what it does not settle: a
  host that backed off in the process it restarted into; the minimum
  fold remains the residual. (#49)

- `ErrUnverifiable` for a path with unhashed responses quotes the
  `agentturn:unhashed` entry before the first of them: its reason, the
  index where the sent and recorded inputs part and the item each
  holds there, and, for a reasoning item, that agentturn v0.0.15
  leaves another model's reasoning out of a request and the format
  cannot describe it (agentsession#56). The runner's `ErrUnreplayable`
  no longer tells a fork run under another model than its base's to
  bind `compact.WithOnFold`; an unbound fold, which writes such an
  entry too, keeps that diagnosis. (#46)

- A compacting configuration seeds its transform from the recorder
  that writes the run: `ConfigWith`'s example passes
  `rec.CompactOptions()`, agentturn v0.0.16's `Recorder.CompactOptions`,
  beside `compact.WithOnFold(rec.Fold)`, so a fork of a base whose last
  fold failed does not ask for that summary again and write a
  `compaction_failed` the product resuming the session would not. (#48)

## v0.0.9 - 2026-10-01

### Added

- `Runner.JudgeFailedRuns`. Judges a task whose run failed, as the
  runner did before this release. (#39)

- `Runner.Samples` and `Runner.GroupJudges`, with the `GroupJudge`
  interface, `Member` and `GroupJudgeFunc`. A runner that samples runs
  each task that many times, each in its own session, and marks each
  run with `Result.Sample`, `Task.Meta["sample"]` and
  `OutcomeDetails.Sample`. Group judges score a task's samples
  together once all are judged, one score per sample, recorded as
  outcomes on each sample's session. A group with an unjudged sample
  is not group judged, and the other samples say so on `Err`. The
  `agenteval:task` record carries `sample`, `samples` and
  `group_judges`, so a store shows a group that was never scored.
  `Report.Sample` looks up one sample, and `Compare` pairs by task and
  sample. (#40)

- `ConfigDiff.FoldFailed`, beside `Folded`: one run's path holds an
  `agentturn:compaction_failed` entry and the other's none. On a
  `Comparison` it is over all the runs of each side. (#37)

### Changed

- A task whose run failed, because the loop or `Answer` returned an
  error, is no longer judged. Its result keeps the error and has no
  scores, no outcome entries are written, and `Summarize` leaves it
  out. An inference failure was scored 0 and counted in the mean, and
  a product taking scores as rewards trained on it. Set
  `JudgeFailedRuns` for an evaluation where a crash counts as a
  failure. (#39)

- Requires agentsession v0.0.19, agenttool v0.0.14 and agentturn and
  its `session` module v0.0.15. From agentturn v0.0.14,
  `compact.WithOnFold` adds a callback rather than replacing one. From
  v0.0.15, `compact.NewLocal` skips a fold whose input is below
  `WithMinFold` (by default the larger of an eighth of the budget and
  twice an empty summary's estimate), backs off from a prefix whose
  fold failed, and sends the transcript unfolded after a summary with
  no text rather than failing the turn.

- The runner seeds a task forked from a base with
  `session.AgentOptions`, as agentturn v0.0.15 says a fork's agent is
  seeded. Before, it seeded with the context's items alone, which
  left out the items the filter keeps from the model, the reasoning
  items' models, and the call IDs reserved elsewhere in the session.

- A replay's divergence at a local fold it did not make, "the
  recording folded here and the request did not", now says that
  agentturn v0.0.15 skips a fold below its minimum and does not fold
  again a prefix whose fold failed, and names `compact.WithMinFold(0)`.

### Fixed

- `Result.Usage` and `CostUSD` count the summary calls of a fold that
  failed, from the usage its `agentturn:compaction_failed` entry
  records, priced under its recorded model or the model in force. A
  configuration whose every fold failed was priced as one that never
  compacts. The exported document's `final_metrics` still leaves
  those calls out, so the two disagree by them until agentsession
  counts them (agentsession#184). (#37)

- A served `replay.Failure` unwraps to a recorded network failure:
  `os.ErrDeadlineExceeded` ("i/o timeout"), `context.DeadlineExceeded`,
  `syscall.ETIMEDOUT`, `ENETUNREACH` and `EHOSTUNREACH` as themselves,
  a host that does not resolve as a `*net.DNSError`, and net/http's
  client timeout as a `net.Error` that timed out. Each was a bare 503,
  so a `Retryable` retrying transport failures alone declined it and
  the replay failed where the recording retried. (#36)

- A failed response entry, the last attempt of a run whose retries
  ran out, is served as a `replay.Failure` naming its step and entry,
  and unwraps to the error it recorded. It was that error alone,
  naming neither replay nor step. (#36)

- A `compaction_failed` record from before agentturn v0.0.13, with no
  attempt count, whose error is "compact: summary response has no
  text" is served as two summary calls, as agentturn v0.0.12 made
  them. It was served as one, and the second call took the next
  step. (#38)

### Upgrading recordings made before agentturn v0.0.13

A strict replay of such a recording under agentturn v0.0.13 or later
diverges at its folds, for two reasons the divergence now names. (#38)

- `compact.NewLocal` sets `max_output_tokens` on a fold's summary
  call, which v0.0.12 never sent. When that is the only difference
  the divergence says so; clear it with `compact.WithRequest`.
- `compact.NewLocal` refuses a summary no smaller than what it folds
  and asks again. A fold v0.0.12 applied with such a summary, as any
  fold on the echo adapter or on a verbose model, is served and
  refused, and the second call reaches the next step. The divergence
  there says the request is the fold's, sent again. Such a recording
  does not replay strictly under v0.0.13.
- Under agentturn v0.0.15 a fold whose summary had no text no longer
  fails the turn, so a replay of a recording whose turn failed there
  goes on past the point where the recording stopped.

## v0.0.8 - 2026-10-01

### Added

- `replay.KindFailedFold`. A replay model serves each
  `agentturn:compaction_failed` entry on the path as the fold that
  failed there, one step per summary call it made, so the fold fails
  again as recorded and the transcript goes on unfolded: a summary
  too large is answered with the request's own input as text, an
  incomplete one with an empty response ended incomplete with the
  recorded reason, one with no text with an empty response, and a
  call that failed with the error its text spells. A strict replay
  checks each call against the request hash the entry records, and
  refuses one with no hash unless `AllowUnhashed`. Under agentturn
  v0.0.13 a summary no smaller than what it folds fails the fold, and
  a strict replay of such a run diverged at the fold's first call.
  The estimates in a replayed too-large fold's error are the served
  summary's, not the recorded one's, which the record does not keep.

- `replay.ErrCallIDRepeated`, wrapping `ErrUnverifiable`.
  `Unverifiable` and a strict `NewModel` refuse a path on which two
  function calls share a call ID, naming the ID and both calls'
  entries. A session agentturn v0.0.11 or earlier recorded against a
  provider that numbers its calls per response holds one, and from
  v0.0.12 the loop renames the repeat, so a strict replay diverged at
  the request after it naming two hashes and nothing about call IDs.
  (#33)

- `replay.Failure`, the error a replay model serves for a failed
  attempt: it names the step and the `agentturn:model_retry` or
  `agentturn:compaction_failed` entry it was served from, and unwraps
  to the rebuilt `openresponses.Error` and to the transport failure
  the recorded text names, when it names one: `ErrTruncatedStream`,
  `io.ErrUnexpectedEOF`, `io.EOF`, `ECONNRESET`, `ECONNREFUSED` or
  `EPIPE`. A `Retry.Retryable` that retries only transport failures
  declined the 503 a cut stream was served as, and the replay failed
  there with an error that named no replay. (#34)

### Changed

- Requires agentsession v0.0.18, agenttool v0.0.12 and agentturn and
  its `session` module v0.0.13. Runs are recorded as
  `agentsession/0.10`, and agentsession v0.0.17 and earlier refuse
  the sessions the runner writes. The fixtures under
  `testdata/sessions` are re-recorded: the echo adapter's summaries
  are now too large, so the `compaction` fixture holds two failed
  folds before its first.

### Fixed

- `replay.Tools` serves every recorded call on a path that repeats a
  call ID. It indexed only the first call with each ID and gave it
  the first output, so the repeat, renamed by the loop, matched
  nothing and a lenient replay ran its real tool. An output now
  belongs to the latest call before it with its ID, as RFC 0001 tells
  a reader, and calls sharing an ID are served by it in path order.
  (#33)

## v0.0.7 - 2026-09-29

### Added

- `replay.KindFailure`. A strict or lenient replay model serves each
  `agentturn:model_retry` entry on the path as a failed attempt: an
  `openresponses.Error` with the status and type its recorded text
  spells, or a 503 carrying the text when it spells none, and
  `Retry-After: 0` so agentturn's default backoff waits for nothing.
  The loop retries, and a `Retry.Revise` that fell back to another
  model or a lower effort sends the request the record hashed, where
  a strict replay diverged at that call. A failed attempt is a step:
  `Model.Steps`, `Served.N` and `Model.Settings` count it. (#29)

### Changed

- Requires agentsession v0.0.15, agenttool v0.0.11 and agentturn and
  its `session` module v0.0.12. Runs are recorded as
  `agentsession/0.9`, a call ID names one call in the whole session,
  and agentsession v0.0.11 and earlier refuse the sessions the runner
  writes.
- Before the first env entry on a path the workspace is absent, so a
  first env entry that names a workspace after a response is a
  substitution: a session recorded with no env entry and resumed
  under `session.WithEnv` in a container no longer replays strictly
  as one environment. (#31)

### Fixed

- A task forked from a run recorded in a container replays strictly:
  the manifest's env entry restates the workspace, directory, VCS
  state and tools in force at the base, where it named no workspace
  and read as a substitution after the base's responses. (#28)
- `ErrSubstituted` names the members that differ when kind and ref
  agree, such as `instance "ctr-2" where it was "ctr-1"`, rather than
  a workspace compared with itself. (#30)

## v0.0.6 - 2026-09-29

### Added

- `Runner.Build` hosts a configuration whose construction can fail or
  holds something to release, such as an agentkit kit: its error goes
  on `Result.Err` rather than surfacing as "config has no model", and
  the close it returns is called once the task is done. It wins over
  `ConfigWith` and `Config`. (#23)
- `Runner.SessionOptions` supplies the options each run's recorder is
  opened with, so a kit-built configuration records its instructions
  parts through `session.WithInstructionsParts`. (#23)
- `replay.ErrSubstituted` and `replay.AllowSubstitution()`. A strict
  replay refuses a path on which a later env entry names another
  workspace than the one in force before it, after a response, which
  RFC 0001 calls a substitution; the error wraps `ErrUnverifiable` and
  names the env entry. `replay.Unverifiable` reports it too, and takes
  `AllowUnhashed` and `AllowSubstitution` to ask about one rule alone.
  `ErrUnreplayable` no longer blames an unbound `WithOnFold` for a
  substitution. (#26)

### Changed

- Requires agentsession v0.0.11, agenttool v0.0.10 and agentturn and
  its `session` module v0.0.11. Runs are recorded as
  `agentsession/0.8`, and the callback given to
  `session.WithInstructionsParts` through `Runner.SessionOptions` now
  takes a `context.Context` first.
- A strict replay's substitution check is `agentsession.SameWorkspace`,
  so members of a workspace the format does not define, such as its
  host, count: the same image resumed on another host is a
  substitution.

### Fixed

- A replayed tool reports every property the original declares:
  `replay.Tools` wraps each tool with `agenttool.Wrap`, so confinement,
  resource, annotations, replay safety and `io.Closer` reach a policy
  and the executor, and a strict replay under the live policy no
  longer asks where the live run did not. (#22)
- `replay.WithLeaf`, `NewModel`, `Unverifiable` and `Tools` resolve an
  entry ID from before the 0.5 migration through its `legacy_id`, as
  `export.At` does. (#24)
- A task whose `Header` names a `Base` starts its agent from the
  context at the base, which `session.Start` seeds the recorder with,
  so the fork's requests are hashed and it replays strictly; it was
  run unseeded and reported `ErrUnreplayable`. (#25)

## v0.0.5 - 2026-09-28

### Added

- A result `replay.Tools` serves carries the record its call's result
  carried as its `Details`, so a wrapper that acts on a result's
  details acts on a replayed call as it did on the live one: a grant
  made on a skill read is made again, and a replay no longer asks where
  the record did not. The record is the tool's custom entry beside the
  call, found by its `call_id` and, in a session from before
  `agentsession/0.6`, by position when one call alone was waiting for
  its output. It is served as a `replay.Record`, which is itself
  `Recordable`, so the replayed session holds the record again beside
  the served call; `replay.DetailsAs[T]()` serves the records of T's
  namespace decoded as a T, for a wrapper that asserts its type. A
  nested call's record is not its parent's; a record the tool wrote
  through `agenttool.WriteRecord` names the call as its result's does
  and cannot be told from it, so a tool whose details are not
  recordable and that wrote one is served that one. A
  wrapper the product builds inside the tools it hands over, as
  agentkit's granting wrapper is, still sits under the replay and sees
  nothing; the seam to wrap each tool where it is made is agentkit's,
  filed there. (#17)
- `Result.ResumeBound` says a prompt was still waiting on input when
  `MaxResumes` stopped resuming it, so a task the bound ended no longer
  reads like one whose answer source declined. (#20)
- `ConfigDiff.Folded` says one run's path held a compaction entry and
  the other's none, so `Compare` of a plain configuration against a
  compacting one no longer reports that nothing differed when the
  first calls were the same. `Empty` counts it. Whether a run folds
  depends on the task, so it does not make a suite's pairs
  non-uniform; the comparison's own `Folded` is over every run of
  each side. (#20)

### Fixed

- `Result.Usage` and `Result.CostUSD` count the folds a compacting
  configuration made and any branch summary on the path, pricing each
  under the model the exporter prices it under, so the report's cost
  column and the exported document's `final_metrics` agree on the
  total whenever every call was priced. They summed the responses alone, while the doc comment said
  the folds were included: a compacting run reported 38 per cent of
  what it spent in the harbor-eval study, and `Compare` could call the
  costlier configuration the cheaper. (#18)

### Notes

- The `replace => ../` in `harbor`'s published `go.mod` stays, since the
  release builds the pair from one commit through it, and the pair is
  tested: `make extracted` copies `harbor` out of the tree, drops the
  replace and builds, vets and tests it against the root its require
  names, and CI runs it on every pull request and on main. It ran
  against the published pair on the v0.0.4 release commit and passed.
  What cannot build is the module cache's copy in place, where the
  relative replace names a directory that is not there; a consumer
  never builds it that way, since Go ignores a dependency's replace.
  `harbor/go.mod` now says this beside the replace. (#19)

### Dependencies

- agentturn and its `session` module v0.0.9 to v0.0.10, agenttool
  v0.0.8 to v0.0.9, and agentsession v0.0.8 to v0.0.9, in the root
  module and in `harbor`. No API of this module changes with them. The
  runner records `agentsession/0.6`, which adds optional members only:
  a run start carries its trigger, a custom record names its call, and
  the header promises `queued`. The fixtures under `testdata/sessions`
  are rewritten in that format.

## v0.0.4 - 2026-09-28

### Dependencies

- agentturn and its `session` module v0.0.8 to v0.0.9, agenttool
  v0.0.7 to v0.0.8, and agentsession v0.0.7 to v0.0.8, in the root
  module and in `harbor`. No API of this module changes with them. The
  sessions the runner records are `agentsession/0.5`, whose entry IDs
  are the hashes of their envelopes, so a `Result.Target` and the
  outcome entries it names carry a `sha256:` hash where they carried
  the ID the store chose, and a `dispatch` entry is written per call as
  it reaches its tool rather than per batch. The fixtures under
  `testdata/sessions` are rewritten in that format.

## v0.0.3 - 2026-09-24

### Dependencies

- openresponses v0.0.9 to v0.0.12, agenttool v0.0.5 to v0.0.7,
  agentturn and its `session` module v0.0.6 to v0.0.8, and agentsession
  v0.0.5 to v0.0.7, in the root module and in `harbor`. No API of this
  module changes with them.

## v0.0.2 - 2026-09-23

### Added

- `Runner.ConfigWith`, the configuration function with the recorder
  that writes the run's session, preferred over `Config` when set. A
  compacting configuration binds `compact.WithOnFold(rec.Fold)` here,
  without which its folds reach no session and the run cannot be
  replayed strictly; a layer that wants to annotate the run it is in
  keeps the same recorder for `Recorder.Annotate` (#1, #7).
- `Runner.Answer` and `Runner.MaxResumes`: a run that ends
  `input_required` is resumed with the answers `Answer` returns, up to
  `DefaultMaxResumes` times, and every resume is recorded, so an
  evaluation of a product whose policy asks measures the whole run and
  not the part before its first ask. `agentpolicy.Engine.Answers`
  satisfies the signature as written, and `Result.Resumes` counts the
  resumes (#7).
- `ErrUnreplayable`, joined onto the result of a run whose session
  cannot be replayed strictly because a response on its path carries
  no request hash. The runner reports it when the run is written
  rather than leaving it to a replay weeks later (#1).
- `replay.ErrUnverifiable`, `replay.AllowUnhashed()` and
  `replay.Unverifiable`. A strict replay refuses a call the record
  carries no hash for rather than serve it unchecked: `NewModel`
  refuses the whole session when a response on the path is unhashed,
  before a call is served, and a fold whose compaction entry recorded
  no fold hash is refused at the call, since whether that matters
  depends on the compactor the replay runs with. `AllowUnhashed()`
  serves them by position instead, which is how a recording made
  before agentturn v0.0.6 replays, and its doc says what it turns off.
  `Unverifiable` is the rule `NewModel` applies, exported so a caller
  can ask before building a model; `ErrUnreplayable` is now that rule
  plus the runner's diagnosis rather than a second copy of it. A fold
  through the compaction endpoint is the one call none of this governs
  — it sends no request the format hashes, so `Model.Compact` serves it
  unchecked in every mode, which the package doc, `Strict`, `Served`
  and the README now say (#2).
- `Served.Recorded` is set for a fold served through `Model.Compact`
  when the compaction entry records a fold hash. The endpoint cannot
  check it, so it is reported rather than compared, and `Got` stays
  empty: a model call was checked exactly when both are set. A tool
  call is reported only when a recorded output was found, so its
  `Match` is always true and its hashes are always empty.
- `replay.Model.BeforeModelCall`, an `agentturn` `BeforeModelCall`
  hook that serves the instructions and the tool list in force at each
  recorded call, and `Model.Settings` and `Model.SettingsAt`, the
  settings every recorded step was made under. A product whose layers
  rebuild the instructions each turn from a store, a skill set or a
  memory block replays strictly with the hook chained and diverges at
  its first call without it (#5).

### Changed

- **Breaking.** `harbor.Load` prefixes `[task]` and `[metadata]` with
  their own table's name in `Task.Meta`, as `Setup` already prefixes
  every other table: the keys are now `task.name` and
  `metadata.name`. Flattened unprefixed, a task carrying the same key
  in both tables lost one of the two values, and which one it lost
  depended on Go's map iteration order. A consumer reading `Meta`
  updates its keys (#3).
- **Breaking.** `replay.Strict()` checks a local fold's own request
  against the hash its compaction entry records, and refuses a
  mismatch with
  `ErrDiverged` as it does for a response, so a summary prompt, a
  budget or a filter that changed is no longer answered with the
  recorded summary and reported as neutral. `Served` carries both
  hashes for a fold. A compaction entry with no recorded fold hash, a
  recording made before agentturn v0.0.6, is refused as
  `ErrUnverifiable` unless `AllowUnhashed()` is set; a fold through the
  compaction endpoint sends no request to check and is served through
  `Compact` as before. A replay that passed while folding differently
  from the recording now fails, which is the point (#2).
- **Breaking.** `judge.Render` strips the raw item passthrough through
  `export.NoPassthrough`, so a judged document keeps the root's
  payload profile name and says which wire profile produced it.
  `judge.StripRaw` is that function under this package's name and is
  deprecated; the two did one job twice and disagreed about that one
  member (#4).
- `Compare` reports `ConfigDiff.BeyondSettings` when two runs' first
  calls sent different requests although their settings were the same,
  which is a transform, a hook or an injected item. A comparison of
  two context strategies reported that nothing differed (#4).
- `harbor`'s package comment holds the Harbor verifier judge, twelve
  lines wrapping `Reward`, and `Load` says that every real Harbor task
  ID holds a slash, since Harbor validates a name as `org/name` (#4).
- The README and `Result.Usage` say that the runner and the exported
  document price the same calls over different scopes, the whole path
  against the context after the last compaction, so the two agree on
  the rate and not on the total (#4).

### Fixed

- A task result no longer names this package twice in front of one
  message. `Run` wraps each failure with `agenteval: task <id>: `, and
  the two errors on that path that come from this package —
  `ErrUnreplayable` and the one `trajectoryAt` returns — already began
  with `agenteval: `. Those two sites now wrap with `task <id>: ` and
  leave the naming to the error, and the sites that wrap another
  package's error, or one with no name of its own, are unchanged.
- `replay` serves a recorded item's own bytes. It streamed each item
  through `openresponses.Emitter`, which promotes an unset status to
  `completed` as it closes an item, so a recording from a server that
  leaves an optional field unset, as Ollama does the status of a
  reasoning item, could never replay: the added field changed every
  later request and the divergence named two hashes and no field. The
  two item events are sent directly and the emitter keeps the output
  indices, the response snapshot and the terminal event (#6).
- `replay` reads a response's output items by the contiguity rule
  `agentsession` is adopting: entries that are not item entries are
  skipped, and the walk stops at the first item entry whose response
  ID differs. A custom entry written between two output items of one
  response, which is where a guard or a policy layer writes its
  verdict, no longer costs the response the items before it.
- `replay.Strict()` no longer reports a call the record carries no hash
  for as a divergence. It compared the received hash against the empty
  string, so a replay under the recorded configuration failed with a
  message describing a mismatch that never happened: `recorded ,
  received sha256:…`. Such a call is refused as `ErrUnverifiable`
  instead, which says what is actually wrong — the record cannot
  describe the request — and `NewModel` refuses it at construction
  rather than at the call.

## v0.0.1 - 2026-09-20

- Initial release: `replay.Model` and `replay.Tools` serve a recorded
  session's model calls, folds and tool outputs; `Task`, `Suite`,
  `LoadSuite`, `FromSession` and the manifest; the judge contract with
  `judge.Exact`, `judge.Contains`, `judge.ToolCalled` and
  `judge.Rubric`; `Runner`, scores written as `outcome` entries,
  `Report` and `Compare`; `price` for costing a run; and the `harbor`
  nested module reading a Harbor task and a verifier reward.
- Depends on `openresponses` v0.0.9, `agenttool` v0.0.5, `agentturn`
  v0.0.6 with its `session` module and `agentsession` v0.0.5, the
  release that implements RFC 0001 draft 0.2: a score is written with
  the format's own `pass` member and `eval` kind, and targets the
  `run` end record the recorder writes, the last entry of the run
  judged.
