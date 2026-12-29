# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Public AI API** (#273). `github.com/axonops/cqlai/pkg/ai` turns a question
  into CQL for one connection: `ai.New(session, cfg)`, then `Ask`, and `Reply`
  for clarifications. It returns the CQL and whether it changes data, and never
  runs it. `ai.Providers()` lists providers and default models. Assistants on
  different sessions do not share schema. A refusal is an `*ai.ProviderError`
  with the HTTP status and the provider's own reason, with the key removed;
  `errors.Is` sorts it into `ErrAuth`, `ErrModelNotFound`, `ErrRateLimited` or
  `ErrUnreachable`. `ai.Check` tests a key and model, `ai.ListModels` lists a
  provider's models, and `AIConfig.HTTPClient` carries every provider request.
  Scenarios in `ai-facade.feature`.
- **Public Go API** (#268). The `db`, `session` and `config` packages moved from
  `internal/` to `pkg/`, so other Go modules can import
  `github.com/axonops/cqlai/pkg/db` to connect, run queries and read schema
  metadata. Behaviour of the CLI is unchanged.
- **OpenTelemetry tracing** (#265). `--otel`, `CQLAI_OTEL=true` (or `1`) or
  `"otel": {"enabled": true}` in `cqlai.json` sends a client span for every
  request CQLAI makes to Cassandra, to the OTLP collector named by the standard
  `OTEL_*` variables, over `grpc` or `http/protobuf`. Spans carry the operation,
  keyspace and host, never the statement text or its values. It is off by
  default, and off it starts no exporter.
- **Credentials from Vault or OpenBao** (#260). `--vault-path database/creds/myrole`
  (or `CQLAI_VAULT_PATH`, or `vaultPath` in `cqlai.json`) reads a username and
  password from the database secrets engine before connecting, using
  `VAULT_ADDR`/`VAULT_TOKEN` or `BAO_ADDR`/`BAO_TOKEN`. The lease is revoked on
  exit when the token is allowed to; it is not renewed. Works in the shell,
  batch mode and `cqlai mcp`.
- **SHOW USER** (#261). Prints the user the connection logged in as, like
  cqlsh, or `(not authenticated)` when it did not log in.

### Fixed

- **OpenAI is asked through its Responses API** (#320). Its current models call
  tools only there, and some refuse the `max_tokens` and `temperature` every
  question carried. Questions to `api.openai.com`, and the provider check, now
  go to `/responses` without them, and ask OpenAI not to store the
  conversation. OpenRouter, Gemini, Ollama, and `openai` with a `url` of its
  own, such as Synthetic, are still asked for chat completions.
- **The default OpenAI model is one that is still served** (#320).
  `gpt-4-turbo-preview` has been shut down, so OpenAI answered nothing until a
  model was named. The default is now `gpt-6.2-sol`, and `openai/gpt-6.2-sol`
  through OpenRouter, where OpenAI models are no longer sent a `temperature` or
  held to 1024 tokens, reasoning included.
- **Built with Go 1.27.5 and `golang.org/x/net` v0.64.0,** which clear the
  known vulnerabilities in Go's standard library and in `golang.org/x/net`
  that cqlai reaches.
- **Gemini answers after a tool call** (#273). A tool's result was sent as
  the model's own turn, and Gemini refuses a request that ends on one
  ("Requests ending with a model turn are not supported"), so a question
  failed with a bare 400 as soon as the model looked anything up. It is now
  sent as the user's.
- **AI-written CQL quotes names that need it** (#274). A keyspace, table or
  column that is not all lower case, or is a reserved word, was written
  unquoted, so Cassandra folded `"Test"` to `test` and reported that it did
  not exist. Such names are now quoted, and spelled as the schema spells them
  whatever case the model used.
- **"Insert 10 rows" inserts 10 rows** (#274). An INSERT plan held a single
  row; it can now hold several, written as one `BEGIN BATCH`.
- **Tab completion quotes a name that needs it** (#257). A keyspace, table or
  column with capitals in its name, such as `MyKeyspace.TableA`, went into the
  prompt as it was, and CQL read it as `mykeyspace.tablea`, which does not
  exist. It now goes in as `"MyKeyspace"."TableA"`. A name typed in quotes
  completes too, and its columns are found: they were looked up in lower case.
- **A name that starts with an underscore, or is a reserved word, is quoted.**
  `_staging` and a column called `order` were written without quotes, which
  Cassandra reads as a syntax error. This is the quoting completion and the
  DESCRIBE output built by cqlai both use. The reserved words are Cassandra
  5.0.9's own list.
- **DESCRIBE takes a quoted name.** The quotes were trimmed off the ends of
  what was typed, so `DESCRIBE TABLE "MyKeyspace"."TableA"` looked for a table
  called `"TableA` in a keyspace called `MyKeyspace"`, and the same went for
  every DESCRIBE that names an object. A name is now read as CQL reads it:
  quoted, as written, and unquoted, in lower case, as cqlsh does.
- **DESCRIBE of a qualified name that is not there no longer crashes cqlai.**
  `DESCRIBE k.nosuch` panicked.
- **Tab after a word that is a keyword but starts a longer one completes it.**
  `AND or` and Tab put a space after OR, where the column was `order`. A
  finished keyword such as `DESC` still gets its space.
- **DROP and the other destructive statements ask again after File > CONNECT.**
  A `cqlai.json` without `requireConfirmation` was read by CONNECT and
  PREFERENCES as having it off, though it is on by default. After a CONNECT,
  `DROP KEYSPACE` ran without asking, and saving PREFERENCES wrote the setting
  off into the file. A file without the key now means confirmation is on, as it
  does at start-up.

## [0.4.4] - 2026-10-12

### Fixed

- **The COPY TO and COPY FROM forms take a folder,** for a partitioned Parquet
  dataset. The File field refused any path ending in `/` with "that is a
  directory", so a partitioned export or import could only be typed. A folder
  now works with `FORMAT` set to `parquet`, and for COPY TO a `PARTITION`. The
  field says which of the two is missing.

## [0.4.3] - 2026-10-11

### Added

- **A wide definition in the SCHEMA view scrolls sideways,** with
  `Alt+←`/`Alt+→`, a trackpad's sideways scroll, or the wheel with `Shift`
  held. A line wider than the pane was cut off, with no way to see the rest.
  `←` and `→` on their own still open and close the tree.

## [0.4.2] - 2026-10-11

### Fixed

- **Clicking a row in the SCHEMA view no longer moves it.** Once the tree was
  scrolled past its first screen, the row clicked was moved to the bottom of
  the pane. The tree now stays where it is, and moves only to keep the
  selection on screen.

## [0.4.1] - 2026-10-11

### Fixed

- **A `USE` in a `SOURCE` file holds.** It was checked and then forgotten, so
  every statement after it that named no keyspace failed. `-f` was not
  affected. The keyspace stays in use after the file, as in cqlsh.
- **`SOURCE` from the File menu says when statements fail.** The errors were
  dropped, so it looked as if nothing had run.
- **Tab completion forgets dropped keyspaces and tables.** It read the names
  once and kept them. It now reads them again after a `CREATE`, `ALTER`,
  `DROP` or `SOURCE`, or a schema change made somewhere else.
- **Dropping the keyspace in use leaves it.** The status line went on naming
  it.

## [0.4.0] - 2026-10-10

### Added

- **Every kind of schema object in the SCHEMA view.** Under each keyspace,
  its tables, materialized views, indexes, types, functions, aggregates and
  triggers are listed in groups, each with its definition.
- **`HELP` opens the Help window,** as `F1` does, and `HELP INSERT`,
  `HELP CREATE TABLE` or any other command shows how it is written, with an
  example and a link to its page in the AxonOps CQL reference. Drag over
  the text to copy it, and Ctrl+click the link to open it. With no browser to
  open, over ssh for example, the link is copied instead. A click on the
  window no longer closes it; a click outside it does.

### Changed

- **COPY TO and COPY FROM CSV go through Cassandra's own conversions.** COPY
  TO writes each value as Cassandra writes it - a timestamp with its
  milliseconds, a date, a duration, a blob as `0x...` - and a collection,
  tuple or UDT as JSON. The header row has the column names alone. COPY FROM
  has Cassandra read each field as its column's type, and leaves the columns a
  file does not have as they are rather than setting them to NULL. Cassandra
  2.1, which reads and writes no JSON, gets the same files by CQLAI converting
  each value by its column's type.
- **Decimal and duration columns are written to Parquet as text,** as varint
  is, so every digit, month and day is kept.
- **The window with AI-generated CQL opens on `Edit`.** `Enter` puts the
  statement in the prompt to read; it no longer runs it.
- **The DROP, TRUNCATE and DELETE confirmation is on by default,** as the
  README said it was. `--no-confirm` turns it off.

### Fixed

- **Statements typed over several lines run as typed.** A `--` or `//`
  comment took the rest of the input with it, not just the rest of its line,
  so a DELETE could lose its clustering condition and delete a whole
  partition. A line the same as the one before it was dropped. A BATCH ended
  at its first semicolon and ran as separate statements.
- **NULLs are NULL,** not `0`, `false`, an empty string or the zero UUID, on
  screen, in JSON and CSV, and in COPY TO. Tuples are shown, not `null`, and
  JSON output works on a table with one. Timestamps keep their milliseconds.
- **Saving PREFERENCES or CONNECT no longer wipes `cqlai.json`** when one
  value in it has the wrong type, and the file is written readable only by
  you, in one step.
- **Tables with a map keyed by a blob, an inet or a collection** no longer
  crash the shell. User-defined types with a decimal, a duration or such a map
  in them are shown correctly, with their fields in order.
- **Paging shows every row.** Past the window's 10,000-row or memory limit,
  rows were skipped; with `PAGING OFF`, nothing past the first 100 rows
  loaded; after looking at the TRACE view, RESULTS stopped scrolling. Rows
  with CJK characters or emoji keep the table's borders in line.
- **Batch mode exits non-zero** when CQLAI refuses a statement, a GRANT fails,
  or DESCRIBE names something that does not exist; Ctrl+C and `kill` stop a
  long `-f` run; and splitting a large file no longer takes minutes.
- **SOURCE** splits its file as the shell splits what is typed, and refuses a
  file that sources itself instead of running until the stack overflows.
- **DESCRIBE KEYSPACE and DESCRIBE SCHEMA** come from the server on Cassandra
  4.0 and later, and the description built for older clusters has static
  columns, the clustering order, quoted names and escaped comments.
- **COPY and Parquet.** A partitioned export no longer writes over its own
  files after 10 partition values. COPY TO reports a read or write failure
  instead of a finished export. SKIPROWS no longer loses the rest of the first
  batch. Parquet is written as it is read, not held in memory to the end, and
  `PER PARTITION LIMIT` no longer reads a whole result in one go.
- **AUTOSAVE** JSON files parse, and starting AUTOSAVE again never writes over
  an earlier file.
- **The schema filter** reads every keyspace's names in seven queries, rather
  than seven a keyspace and one more a table.
- **SHOW, CONSISTENCY and the other session commands** no longer crash when
  not connected, and act on the current connection after FILE > CONNECT.

### Security

- **A materialized view is hidden and redacted as its base table is** by the
  MCP server.
- **Secret settings are masked by `query`,** as by `node_status`, and cannot
  be read another way, such as JSON, an alias or a guess in WHERE.
- **`list_roles` leaves out permissions on hidden keyspaces and tables.**
- **The MCP audit log keeps no values:** UUIDs and booleans are replaced as
  strings and numbers are, and an error repeating a value has it taken out.
- **MCP resource and prompt reads count against the rate limit,** and a
  change to the limit holds from the next call.
- **The MCP gate ends a `--` comment at a carriage return,** as Cassandra
  does, so it judges the statement Cassandra runs.
- **A multi-line statement proposed over MCP** goes through the confirmation
  window like any other.
- **`--debug` no longer writes passwords to the debug log,** from `cqlshrc`
  or from `CREATE ROLE` and `ALTER ROLE`.

## [0.3.6] - 2026-10-10

### Changed

- **The history files are in `~/.cassandra`,** beside cqlsh's own history:
  `~/.cassandra/cqlai_history` and `~/.cassandra/cqlai_ai_history`. They were
  in `~/.cqlai`. The old files are moved the first time they are used, with
  what they hold, and `~/.cqlai` is removed once it is empty. A history file
  set in the settings is left where it is.
- **`THIRD-PARTY-LICENSES` is up to date.** It now covers every module
  compiled into cqlai, among them the Bubble Tea v2 stack, and drops the ones
  no longer built. Each licence in `NOTICES.txt` links to its own repository
  at the version built.

## [0.3.5] - 2026-10-10

### Added

- **System keyspaces for the MCP server.** Tick `System keyspaces` under MCP
  SERVER in PREFERENCES (`"systemKeyspaces": true` in `cqlai.json`). With no
  keyspace list, `system`, `system_schema`, `system_traces` and the other
  system keyspaces are then visible too. `system_auth`'s data never is.
- **Auto fetch for the MCP server.** With `Auto fetch` ticked
  (`"autoFetch": true`), `query` and `trace_query` return every row in one
  call, reading the pages themselves. The timeout applies to each page read.
  On a large table that can be a lot of rows.

### Changed

- **The MCP client chooses the page size.** A `page_size` it asks for is used
  as asked. The setting, until now `Max rows` and now `Page size`, is the page
  size used when the client does not ask. It is still 100 unless set.
  `connection_info` reports it as `page_size`, with `auto_fetch`.

### Fixed

- **System tables no longer show what the MCP settings hide.** With
  `system_schema` visible, its rows described the tables and columns of hidden
  keyspaces. When anything is hidden, by a deny list, a keyspace list, or the
  system keyspaces left out, a row about something hidden is now left out. A
  `SELECT` on `system_schema`, `size_estimates` or a virtual table kept by
  table then has to return `keyspace_name` and the table name, so each row can
  be checked. When nothing is hidden, nothing is filtered or refused. Rows
  describing `system_auth`'s tables are kept, because they are the same in
  every cluster.

## [0.3.4] - 2026-10-09

### Added

- **TLS for the MCP server.** `cqlai mcp` serves HTTPS, at TLS 1.2 or
  later, when given a certificate and key. With a client CA, every client
  has to show a certificate that CA signed. They are set in PREFERENCES under
  MCP SERVER (`TLS certificate`, `TLS key`, `TLS client CA`), in the `mcp`
  block of `cqlai.json` (`tlsCert`, `tlsKey`, `tlsClientCA`), or with
  `--tls-cert`, `--tls-key` and `--tls-client-ca`.
- **The address the MCP server listens on.** `Listen on` in PREFERENCES,
  `listen` in `cqlai.json`, or `--listen`. It is `127.0.0.1` unless set. On
  any other address the network can reach the server, so it then needs TLS,
  and the token or a client CA. Without them it does not start, and
  `FILE > MCP SERVER` says why.

### Changed

- **The MCP token is off unless turned on.** Turn it on with `Require token`
  in PREFERENCES, `"token": true` in `cqlai.json`, or `cqlai mcp --token`.
  With it off, the client configuration has no `Authorization` header. A
  request from a web page is still refused, with the token on or off.
- **The MCP token and audit log are in `~/.cassandra`,** beside `cqlai.json`:
  `~/.cassandra/cqlai_mcp_token` and `~/.cassandra/cqlai_mcp_audit.log`. They
  were hidden files in the home directory. An old file is moved the first time
  it is needed, so a client set up with the old token keeps working.

## [0.3.3] - 2026-10-09

### Security

- **Built with Go 1.27.2 and `golang.org/x/net` v0.60.0.** v0.3.2 had 12
  known vulnerabilities. They are in Go's `net/http`, `net/textproto`,
  `crypto/tls` and `html/template`, and in the HTTP/2 code in `x/net`. The
  `net/http` server ones apply while `cqlai mcp` is serving. govulncheck
  finds none in this release.
- **Hidden keyspaces stay hidden from an MCP client when every keyspace is
  allowed.** With a deny list and no keyspace list, the `query` tool could
  read the system keyspaces. Through them it could see the names of hidden
  keyspaces, tables and columns, their sizes, and the statements traced
  against them. Now, when every keyspace is allowed, `system` and every
  `system_` keyspace are hidden as well. A keyspace list can still name one.
  `node_status` still reads `system_views`, unless it is denied or left out
  of a keyspace list. The CHAT view is unchanged.

### Changed

- **Every dependency is at its latest version.** Among them are
  `anthropic-sdk-go` v1.79.1, `bubbletea` v2.1.0 and `arrow-go` v18.8.0.
- **Building from source needs Go 1.27.**

### Fixed

- **`DESCRIBE FUNCTION` with a quote in the name.** The name is now written
  into the lookup as a quoted CQL string.
- **The APT and YUM install instructions.** The repository key, suite and
  YUM address they gave did not exist. They now match the repositories.

## [0.3.2] - 2026-10-08

### Added

- **Release binaries and tarballs for Linux and macOS.** Each release now has
  `cqlai-<version>-<os>-<arch>.tar.gz` for `linux-amd64`, `linux-arm64`,
  `darwin-amd64` and `darwin-arm64`. The binary inside is called `cqlai`. The
  binaries on their own are `cqlai-linux-amd64`, `cqlai-linux-arm64`,
  `cqlai-darwin-amd64` and `cqlai-darwin-arm64`, so
  `releases/latest/download/<name>` always gets the newest. The macOS
  binary is signed and notarized. Its checksums are in `SHA256SUMS-macos.txt`.
- **Pick a completion with the mouse.** A click on an entry in the
  completion list uses it, the same as Enter. The wheel moves through the list.

### Changed

- **The Linux tarballs are renamed.** `cqlai-linux-amd64.tar.gz` is now
  `cqlai-0.3.2-linux-amd64.tar.gz`, and the binary inside is `cqlai` rather
  than `cqlai-linux-amd64`.

### Fixed

- **Tab in a comma-separated PREFERENCES setting keeps the names before it.**
  It used to replace the whole list with the name picked.
- **Esc works in every dialog.** It did nothing in some of them, such as
  "No AI provider is configured" from the trace analysis.
- **Ctrl+U deletes all of a line of Japanese or other wide text.** It
  deleted half of it. Ctrl+K, Ctrl+W, Ctrl+Y, Alt+D and Ctrl+Left/Right had
  the same problem.
- **Option+F, Option+H, Option+D and Option+B work on a Mac** without
  changing the terminal's settings. macOS types `ƒ`, `˙`, `∂` and `∫` for
  them, and those are now read as the shortcuts. The README gives the
  setting that makes Option send Alt for the rest.
- **Esc in the console no longer asks to quit.** It also cleared what was
  typed.
- **The completion list no longer covers the prompt,** and its key help no
  longer wraps onto a second line.

## [0.3.1] - 2026-10-07

### Fixed

- **`TRACING ON` works in the shell while an MCP client is connected.** With
  `cqlai mcp` running, a client that called `describe` before anything was
  typed in the shell took over the shell's settings: `TRACING ON`, typed or
  picked on the status bar, turned on tracing for the model's session, and the
  status bar stayed `Trace: OFF`. `CONSISTENCY`, `PAGING`, `OUTPUT` and
  `AUTOFETCH` went the same way. The MCP server now runs its `DESCRIBE`
  statements apart from the shell's.

## [0.3.0] - 2026-10-07

### Added

- **An MCP server.** An AI assistant can work with one cluster through CQLAI,
  over the Model Context Protocol. There are two ways to run it:
  - `cqlai mcp` opens the shell and serves MCP at `http://127.0.0.1:7845/mcp`,
    for whichever connection is picked in `FILE > CONNECT`. Every request has
    to carry the token kept in `~/.cqlai_mcp_token`, and requests from a web
    page are refused. `FILE > MCP SERVER` prints a client configuration ready
    to copy, and the status bar shows `MCP: :7845`.
  - `cqlai mcp --headless` serves it on stdin and stdout, for a client that
    starts CQLAI itself.

  Neither needs a cluster to start: a tool called without one says so, and the
  next call tries again.

  The tools: `connection_info`, `list_keyspaces`, `list_tables`, `get_schema`,
  `fuzzy_search`, `describe`, `query` (a page at a time), `trace_query`,
  `node_status`, `table_size`, `list_roles` and `propose_change`. Keyspace and
  table definitions are offered as resources, and the client is told when the
  schema changes. Two prompts, `review_table` and `diagnose_query`, use the
  same instructions as `Alt+A`.
- **The MCP server never changes anything.** A model that wants an `INSERT`,
  `UPDATE`, `DELETE`, `BATCH`, `CREATE`, `ALTER`, `DROP` or `TRUNCATE` proposes
  it with `propose_change`, and gets back the statement and what it will do -
  warnings written into CQLAI for each kind of statement, not the model's own
  account. In `cqlai mcp` the statement is also put in the prompt, unrun, and
  running it is always confirmed.
- **What the model may do is set in `PREFERENCES` and `CONNECT`**, under
  `MCP SERVER`: which of `SELECT`, `DESCRIBE` and `LIST` it may run, which
  keyspaces it can see, tables it can never see, columns whose values are
  hidden, whether scans are allowed, and the limits. A connection's settings can
  only narrow the ones in `PREFERENCES`. In the shell they apply as soon as they
  are saved.

  Every statement passes one gate: one statement per call, a permitted command,
  tables named as `keyspace.table`, nothing hidden, and no `ALLOW FILTERING` or
  cross-partition aggregate unless scans are allowed. `system_auth` is always
  hidden. A redacted column's values cannot come back by alias, `JSON`, a
  function or a guess in `WHERE`. What is refused comes back as the statement,
  for the user to run if they choose. Every call is written to
  `~/.cqlai_mcp_audit.log`, without values. The server keeps a session of its
  own, apart from the shell's.
- **The schema tree can be filtered.** The heading above the `SCHEMA` tree is a
  filter: Up from the top row, `/` with nothing at the prompt, or a click gives
  it the keys. The tree narrows to the keyspaces and tables whose names contain
  what is typed, a table shown under its keyspace without opening it. `Esc`
  clears it, with what was found still selected.

### Changed

- **`fuzzy_search` finds keyspaces, and names by their sound.** It searched
  table names only, and only as spelled. It now searches keyspaces too, and
  finds names that sound alike (`hyto` finds `hayato`), have the search's
  letters in order, or are a typo away, saying why each matched. The `CHAT`
  view uses the same search.
- **The `CHAT` view's tools see the virtual keyspaces.**
- **The shell confirms a `DELETE` inside a `BATCH`, or a `DROP` behind a
  comment**, as it does one on its own: the check reads the statement rather
  than its first word.

### Fixed

- **A Console message of several lines is no longer double-spaced** when one of
  its lines is wider than the Console.

### Known issues

- The shell asks before a dangerous statement only when `requireConfirmation`
  is in the configuration file, or a connection flag is given. A statement
  proposed through MCP is always confirmed.

## [0.2.6] - 2026-10-05

### Fixed

- **Virtual keyspaces and tables are visible everywhere.** Cassandra 4.0 added
  tables the node computes rather than stores - `system_views.clients`,
  `.settings`, `.thread_pools` and forty-odd more. They are listed in
  `system_virtual_schema`, not `system_schema`, and every question CQLAI asked
  about what exists was asked of `system_schema`: a `SELECT` from
  `system_views.clients` worked, and `USE system_views` said the keyspace did
  not exist. They now appear in `USE`, `DESCRIBE KEYSPACES`, `DESCRIBE KEYSPACE`,
  `DESCRIBE TABLES`, the schema browser, the keyspace chooser and completion.
  `DESCRIBE TABLES` shows each one's key - the one thing a virtual table can be
  filtered on - and `virtual` where a stored table shows its compaction.
  `DESCRIBE SCHEMA` still leaves them out: it is meant to be replayed on another
  cluster, and a virtual table cannot be created with CQL.

  Before 4.0 there is no `system_virtual_schema`, and nothing changes.
- **`WHERE` completes the table's columns.** At a column after `WHERE`, `AND` or
  `SET`, completion offered the note `<column name>` rather than the columns -
  for every table, stored or virtual - because the walk over the statement had
  no way to ask what the columns were. It asks now.

## [0.2.5] - 2026-10-03

### Fixed

- **A definition line wider than the pane is copied whole.** Selecting a line
  that spills past the right edge - a long `PRIMARY KEY`, a compaction map -
  copied only the part of it that was showing.

  Two causes. The pane bound clamped the right edge, and that bound is there to
  keep a selection out of the tree, which is to the *left*: nothing is to the
  right but the edge of the screen, so the definition is unbounded on that side
  now. And that alone changed nothing, because for a drag along one line the
  end column is wherever the pointer was - and the end of a line truncated on
  screen cannot be pointed at. A drag held against the right-hand edge runs to
  the end of the line.

  The tree keeps its bound on both sides: the divider and the definition are to
  its right and neither belongs in a selection of it.

### Known limitation

The definition pane has no horizontal scrolling, so the rest of a wide line can
be copied but not read.

## [0.2.4] - 2026-10-02

    [ Review Schema Alt+A ]        [ Analyse Trace Alt+A ]

### Added

- **The AI buttons name the key that works them.** `Alt+A` had been bound since
  the feature shipped and was nowhere written down in the schema browser: the
  trace view had a line of text beside its button saying so, and the definition
  pane has no room for one, so nothing on screen said the button had a key at
  all - which is indistinguishable from not having one. Both buttons carry it
  now, and the trace's separate hint is gone, since with the key on the button
  it said it twice on one row.
- **`Alt+A` in the help inside the app**, which did not list it.

### Changed

- **A button that cannot run says so over the view, not in the console.**
  Picking `Review Schema` with no AI provider configured wrote a line into the
  console and switched to it, so being told why the button did nothing cost you
  the schema view and your place in it. It is a window over the view now, with
  one button, dismissed by Enter or Esc. The same for `Analyse Trace`, and for
  either button with nothing to work on.

### Documentation

- The README prose, both diagrams and the feature list show the buttons as they
  are drawn, key and all. A test asserts it, so the key cannot be taken off one
  button and left on the other.

## [0.2.3] - 2026-10-02

Selecting a definition out of the schema browser: it took the tree with it, it
crashed if you dragged off the bottom, and it could not reach past the screen.
All three were the same defect - a figure or a rule written in two places, with
only one copy maintained.

### Fixed

- **A selection stays in the pane it started in.** The view is two panes side
  by side, so a line of it is `tree │ definition`, and the rule every flowing
  selection uses takes the lines between its ends whole. Dragging over a
  definition to copy it copied the keyspace and table names beside it. The copy
  and the highlight each worked the span out separately, so that is one
  function now and what is painted is what is copied.
- **Dragging a selection off the bottom no longer crashes.** Dragging past an
  edge scrolls the content, and the guard against a view with no viewport to
  scroll was written on the top edge only - so the bottom edge dereferenced nil
  in the two views that draw as blocks rather than through a viewport, the
  schema browser and the trace. One rule for both edges.

  ```
  panic: runtime error: invalid memory address or nil pointer dereference
  ui.(*MainModel).extendSelection(...) selection.go:281
  ```
- **A definition taller than its pane can be selected whole.** The drag stopped
  at the bottom of the screen, so a long `CREATE TABLE` could only be copied a
  screenful at a time. The span is over the definition now rather than over the
  rows that happened to be painted, with the pane's scroll offset - the shape a
  viewport-backed view already has, where the scroll moves the text and the
  span together. So the drag scrolls, and the whole definition comes back
  ([#219](https://github.com/axonops/cqlai/issues/219)).

The tree deliberately does not scroll under a drag: it is a list of rows picked
with the keyboard, not a document to drag through.

### Documentation

- The README described 0.1.x. It now mentions the schema browser, saved
  connections, `PREFERENCES`, the `FILE` menu, statement-wide tab completion,
  and that the AI reads a trace and reviews a table rather than only writing
  CQL. `Coming Soon` is gone - what was on it has shipped.
- Three things in the AI section were wrong rather than missing: Anthropic was
  described as Claude 3, which is retired; "Queries are validated against your
  current schema" named a validator that carried `Schema: nil` and was deleted
  in 0.2.0; and nothing said the AI can be pointed at a trace or a definition.
- `docs/INSTALLATION_jp.md` gained the Runtime Requirements section its English
  counterpart has, and the Go 1.21 prerequisite that cannot build a module
  declaring `go 1.26.6`.

## [0.2.2] - 2026-09-25

Three things that were silently not working: a copy that went nowhere and said
nothing, a view that ate the keys for getting out of it, and no shortcut for
quitting at all.

### Added

- **`Ctrl+Q` quits**, and the FILE menu shows it beside `QUIT`. It asks first,
  the same as picking `QUIT` does — a shortcut printed next to an entry has to
  do what that entry does. `Ctrl+Q` on all three platforms, macOS included:
  `⌘+Q` never reaches a terminal application, because the terminal takes it and
  quits itself.

### Fixed

- **The shell's keys are no longer typed into the AI conversation.** In CHAT,
  `Alt+F` opened no FILE menu, `Alt+H` and `F1` opened no help, and the letters
  went into the message instead. The view handed every key it did not recognise
  to its input field, and the list of keys it let past named `F2` to `F6` and
  nothing else — a second copy of the main handler's list, which stopped being
  updated when `Alt+F` and `Alt+A` were added. There is one list now, and the
  view keys come from the tabs themselves.
- **Copying says when it had nowhere to go.** On a stock Linux desktop a
  drag-select copied nothing and said nothing: no VTE-based terminal supports
  OSC 52 — GNOME Terminal and Ptyxis are built on it — and `wl-clipboard`,
  `xclip` and `xsel` are none of them installed by default. Pasting back inside
  CQLAI went on working, because that falls back to what CQLAI itself last
  copied, so it looked as though the copy had worked. The first copy in a
  session that finds no clipboard tool now says so, and names the one to
  install.

  Nothing in a build can make that copy work — what is missing is the tool:
  `sudo apt install wl-clipboard`, or `xclip` on X11.

### Documentation

- The README gave a package name where it should have given a command, and said
  a selection "lands on the system clipboard when you let go" without saying
  what Linux needs first. `docs/INSTALLATION.md` gains a **Runtime
  Requirements** section, which is where someone looks before hitting this
  rather than after.
- Its prerequisites said Go 1.21, which cannot build a module declaring
  `go 1.26.6`.
- The README said "There is no right-click paste" two paragraphs after another
  section describing right-click paste in detail. There is one.
- Tests now fail when the README does not name a clipboard tool CQLAI tries,
  when a README or the in-app help does not name the quit key, and when the
  macOS column offers a key the terminal takes.

### Known limitation

The note about a copy having nowhere to go is written to the CONSOLE view,
which the RESULTS view does not draw — so copying query output, which is the
likeliest place to do it, will not show it. It belongs on the row above the
prompt, which every view draws.

## [0.2.1] - 2026-09-23

Copying with the mouse did not reach the system clipboard. On macOS nothing was
copied at all; on Windows the clipboard was cleared instead. Both looked like
they had worked, because pasting back into CQLAI falls back to what CQLAI
itself last copied, so the text never had to leave the process to seem fine.

### Fixed

- **macOS**: releasing a drag-selection wrote the text out through OSC 52 only.
  Terminal.app drops that write outright and iTerm2 refuses it until
  "Applications in terminal may access clipboard" is enabled, so the highlight
  appeared and the clipboard never changed. `Command + C` could not make up for
  it: mouse reporting is on by default and has already taken the terminal's own
  click-and-drag selection away. Copying now also tells the machine, through
  `pbcopy` — the same way the paste side already asks it with `pbpaste`
  ([#210](https://github.com/axonops/cqlai/issues/210)).
- **Windows**: the new write went out as `powershell.exe -NoProfile -Command
  Set-Clipboard`, which runs the cmdlet with no `-Value`. A process's stdin does
  not reach the PowerShell pipeline, so it cleared the clipboard rather than
  setting it — and exited 0, which the caller took for success and stopped
  trying. Copying in CQLAI silently destroyed whatever you had copied
  elsewhere. The text is piped in with `$input` now, and `clip.exe` follows as a
  second route for a machine where PowerShell is missing or refuses to run.

Over ssh with no clipboard tool, OSC 52 is still the only route that can work,
and it is still taken. Locally one of the two lands.

## [0.2.0] - 2026-09-18

Sixty merged changes since 0.1.7, most of them the terminal UI. CQLAI stopped
being a prompt that prints tables and became a shell you can work in with the
mouse, with the views on tabs, the file operations on a menu, the settings in a
window, and the AI reading what is already on screen rather than only writing
CQL.

### Added

- **Clickable tabs for the views**, with the key for each on the tab. `RESULTS`
  holds two tabs of its own — the last query's output, and the trace of the
  requests that fetched it. A view with nothing to show is dimmed rather than
  hidden.
- **SCHEMA browser** (`F3`): the cluster's keyspaces and tables in a tree, with
  each object's definition beside it. It notices a schema change wherever it
  was made, including from another window, and forgets what a DDL statement
  changed rather than showing a stale definition.
- **FILE menu** (`Alt+F`): `SOURCE`, `COPY TO`/`COPY FROM`, `SAVE RESULTS`,
  `AUTOSAVE`, `CONNECT`, `PREFERENCES` and `QUIT`, each with a form. Path
  fields complete as you type and open a file browser you can walk with the
  keyboard or the mouse.
- **PREFERENCES window**: every setting in `cqlai.json`, edited in the shell and
  written back to the file it was loaded from. `CHAT` holds which provider to
  ask; each provider's key, model and URL are in its own section.
- **CONNECT window with saved connections**: a list on the left, the settings on
  the right, a default connection at the top, and the one in use marked. CQLAI
  now starts without a cluster and connects from here.
- **Mouse throughout**: drag to select text and it lands on the system
  clipboard, right-click to paste, click the status line settings and the query
  info fields to change them, click the tabs, drag the line between panes to
  resize them, and scroll with the wheel over whichever pane the pointer is on.
- **Trace analysis with the AI** (`Alt+A` in the TRACE tab): where the time
  went, what the trace shows that the timings do not, and what to change —
  under the trace it is about, in a pane you can resize and copy out of.
- **Schema review with the AI** (`Alt+A` in the SCHEMA view): what a table is,
  what will go wrong with it, and what to change, including when a change means
  writing the data again somewhere else.
- **Tab completion for whole CQL statements**, including table properties,
  `CREATE` of every object, and DML. Where a name cannot be looked up it says
  what to type — `<table name>`, `<column name>`, `<value>` — rather than
  stopping with no suggestion.
- **Help window** (`F1` or `Alt+H`), scrollable, listing every command and key.
- **`AUTOSAVE`** — what `CAPTURE` was — now takes a directory and writes every
  query from then on.
- **Parquet output** from the Save window, with values converted from their
  displayed form.
- Scrollbars for the Console, the Command History list, and both trace panes.
- Key column markers in results, with the position of each in the primary key,
  and a line under each column name saying what it is.
- Gemini and Ollama can now be used for chat. Neither ever worked: Gemini had
  configuration and no code behind it, and Ollama read replies from its
  OpenAI-compatible endpoint in the shape of its own API, so every reply parsed
  as empty.

### Changed

- Migrated to **Charm v2** (`bubbletea`, `bubbles`, `lipgloss`).
- The default configuration path is now `~/.cassandra/cqlai.json`, beside
  `cqlshrc`.
- One set of AI provider clients. A second set behind an `AIClient` interface
  was unreachable, and routing one feature through it added 5.1MB to the binary
  — the reason ANTLR was removed from this project. OpenAI, OpenRouter, Gemini
  and Ollama are one conversation with four addresses.
- Switching `OUTPUT` redraws the result on screen from the values behind it,
  rather than leaving the previous format there.
- `ASCII` dropped from the Save formats.
- The AI tab is left out entirely when no provider is configured.

### Fixed

- Clicking the header row crashed CQLAI.
- The Save window wrote no file, for any format.
- Collection columns were saved as `null` rather than as text.
- `ReadBatch` discarded every row past the first batch.
- `NULL`s were lost when scanning rows.
- `COPY FROM PARQUET` formatted values into the statement instead of binding
  them, in both the single-file and partitioned readers.
- `Close` reported an error on success in the Parquet writer.
- `DESCRIBE` ordered primary key columns arbitrarily rather than by schema
  position.
- Paging did not reach the end of `EXPAND` output.
- A trace captured only the first page of a paged query, and reported that
  page's row count as the query's.
- `go install` failed on a self-replace directive.
- The AI was handed an empty database by the schema context.
- Row counts, sideways scrolling and `PAGING`; the status and info bars now fit
  the terminal; `scrollInfo` no longer draws past the right edge; the command
  history closes when you press outside it; the trace scrolls sideways.
- The destructive-operation warning above a generated `DROP` or `DELETE` is now
  actually set — it was written by a validator only the unreachable half of the
  AI package called.
- `temperature` is no longer sent to Anthropic models that reject it.

### Security

- All reachable vulnerabilities cleared; `arrow-go` upgraded to `v18.7.0`.

### Build

- Leftover ANTLR references removed from the build.
- Documentation is checked against the code that decides it: the views and
  their keys, the FILE menu, and the configuration paths all fail the build
  when the README and the code disagree.

## [0.1.7] - 2026-06-02

### Added

- BDD test suites (godog) covering pure-logic packages: `validation` command
  syntax + dangerous-command guard, `batch` CQL statement splitter and shell
  command detection, `router` SAVE-command parser, `ai` JSON command parser,
  and `router` COPY WITH-clause option parser. 116 new scenarios.
- CI job `bdd-tests` running all godog suites on every push.
- Cassandra 5.0 integration step in `cassandra-tests` job — runs the Go
  `+build integration` suite (`go test -tags integration ./test/integration/...`)
  against the live Cassandra 5.0 service container.

### Changed

- Repo-wide `gofmt` pass — formatting only, no behavioural changes.

### Fixed

- `COPY FROM PARQUET` no longer emits set literals (`{...}`) for `list<...>`
  columns whose names happen to match the old heuristic (`tags`, `*_set`,
  `*_nums`, anything containing `unique`). Collection brackets are now chosen
  from the destination table's `system_schema.columns.type` — both for the
  single-file and partitioned readers. Unblocks `TestRoundTripCollections`
  on Cassandra 5.0; CI `-skip` flag removed
  ([#81](https://github.com/axonops/cqlai/issues/81)).

### Security

- Bump transitive `github.com/apache/thrift` from `v0.22.0` to `v0.23.0` to
  resolve [CVE-2026-41602](https://nvd.nist.gov/vuln/detail/CVE-2026-41602)
  (`TFramedTransport` integer-overflow, GHSA-wf45-q9ch-q8gh, CVSS 7.5).

### Build

- Bump Go toolchain from `1.26.1` to `1.26.3` across `go.mod`, all GitHub
  Actions workflows, and Docker build images.
