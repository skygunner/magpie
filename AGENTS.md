# Notes for coding agents

## Integrating this production fork

Use `~/Projects/magpie` as the only daily entry on this workstation.
Check `git status -sb`, `git worktree list` and the current branch before editing.
The main checkout owns `~/Projects/magpie/.git`. Use
`git rev-parse --path-format=absolute --git-common-dir` to verify the shared repository.
Preserve existing changes and keep private deployment files outside Git.
Read `~/.agents/skills/upgrade-magpie/SKILL.md`, [the process](docs/fork/README.md)
and [the generated ledger](PATCHES.md) on `integration/nightly`.

- For sequential work, use `git switch` in the clean checkout. Branch from
  `integration/nightly`, verify the change, then fast-forward nightly.
  Use a temporary worktree under `~/.cache/magpie-worktrees` only for
  concurrent work, a live checkout or side-by-side comparisons. Remove
  only your own clean, idle temporary worktree when finished. Preserve branches.
  For an upstream report, base a separate fix on the verified upstream
  commit, publish only the test or code fix to the fork with authorization,
  and follow the upstream contribution policy. Keep local governance out of it.
  Preserve fork history, verify behavior before retiring or keeping a patch,
  keep the upstream mirror clean and never auto-merge a watch report.
- Register scope, regression checks and decisions in `patches.yaml`. Commit
  source first, review the changed IDs, regenerate via `python3 -B scripts/forkctl.py sync --reviewed ID ...`,
  commit the registry and generated files, then run `python3 -B scripts/forkctl.py check`
  on the clean candidate. No missing or skipped required tests. Review
  upstream issues, PRs and contribution rules. Keep private logs outside Git.
- Record every attempt under `docs/fork/evidence/`. Use the tested
  `scripts/deploy-docker1.sh --accept-only --no-rollback` with image and
  container assertions and the preflight snapshot. Keep the backup and prior
  container. Alert the owner first on failure. Repair forward under a new version.
- Merge the entire pinned upstream release history. Reassess fork patches
  individually. Before deploying, require both
  `git merge-base --is-ancestor "$TARGET" "$BUILD"` and zero from
  `git rev-list --count "$TARGET" --not "$BUILD"`. Review conflict resolutions
  for lost upstream behavior and record the counts. Never substitute selected
  upstream cherry-picks for the full release merge.
- Formal promotion requires a successful transaction, matching ACCEPTED receipt,
  real inference and an independent ten-minute observation with 11 healthy
  samples. Verify the exact source archive, live image, version and IDs through
  `scripts/production_gate.py`. Use `refs/heads/production/stable` and
  `refs/tags/deployed/<version>` for the actual build. A legacy tag also
  has the name production/stable. Always qualify refs. Keep the original
  receipt unchanged. Never force-push, rewrite released tags, publish or
  deploy without the corresponding owner authorization.
- After every authorized formal production promotion, automatically sync
  the three release refs to origin (skygunner/magpie). The owner has granted
  standing authorization for this step unless explicitly overridden.
  After forkctl status passes, confirm a clean reviewed nightly including
  release evidence and verify both production refs resolve to the live build.
  Check the sole push destination and read URL before sending. Run
  `git -c push.followTags=false push --atomic origin refs/heads/integration/nightly refs/heads/production/stable refs/tags/deployed/<version>`
  with the actual version. Compare all three exact remote object IDs via
  `git ls-remote --refs` with the frozen local IDs, even after a no-op.
  Report version and all three IDs. Missing refs, divergence or errors leave
  sync pending. Recheck remote state before retrying. Never force, replace
  tags, split the push or roll back production because of sync failure.
  This grant excludes upstream publication, Docker Hub and other refs.

## Subsystem design and review

Before changing a documented subsystem, read its
[design reference](docs/subsystems/README.md) and verify the linked source.
When preparing or reviewing a PR, follow the same page's documentation update,
semantic change description, and review rules.

## Code standards

Write and review changes against the [code standards](docs/code-standards.md).

## Translations

Before adding or changing a string the user sees, read
[translating](docs/translating.md): where each language's words live,
what checks them, and the Korean glossary.

## Community PRs

Before reviewing a community PR, read [contributors](docs/contributors.md):
what stops a review for possible harm, what is closed unreviewed, and the
authors whose PRs are closed on sight.

## Lessons

Before changing code, read [LESSONS.md](LESSONS.md): what recent merged
work got wrong and the rule that would have caught it.

## Built-in subscriptions that a plugin serves

These built-in subscriptions are retired. Reaching them can break their
vendors' terms, so they moved out of magpie into community OpenCode plugins,
which keeps magpie itself from being banned. Each one has a plugin that does
the same job:

| Subscription | id | Plugin (npm) | Mover |
| --- | --- | --- | --- |
| Antigravity | `antigravity` | `@magpie-community/opencode-antigravity-auth` | `internal/provider/migrate_antigravity.go` |
| Command Code | `commandcode-plan` | `@magpie-community/opencode-commandcode-auth` | `internal/provider/migrate_side.go` |
| Cursor | `cursor` | `@magpie-community/opencode-cursor-auth` | `internal/provider/migrate_side.go` |
| Devin | `devin` | `@magpie-community/opencode-devin-auth` | `internal/provider/migrate_side.go` |
| Factory | `factory` | `@magpie-community/opencode-factory-auth` | `internal/provider/migrate_factory.go` |
| Grok | `grok` | `@magpie-community/opencode-grok-auth` | `internal/provider/migrate_side.go` |
| Kiro | `kiro` | `@magpie-community/opencode-kiro-auth` | `internal/provider/migrate_kiro.go` |
| Xiaomi MiMo | `mimo-app` | `@magpie-community/opencode-mimo-auth` | `internal/provider/migrate_mimo.go` |
| Qoder, Qoder CN | `qoder`, `qoder-cn` | `@magpie-community/opencode-qoder-auth` | `internal/provider/migrate_qoder.go` |
| WorkBuddy, WorkBuddy AI | `workbuddy`, `workbuddy-ai` | `@magpie-community/opencode-workbuddy-auth` | `internal/provider/migrate_workbuddy.go` |
| ZCode | `zcode` | `@magpie-community/opencode-zcode-auth` | `internal/provider/migrate_zcode.go` |
| Zed | `zed` | `@magpie-community/opencode-zed-auth` | `internal/provider/migrate_zed.go` |

The `movers` map in `internal/provider/migrate*.go` is the source of truth.
`TestMovedBuiltinsSayTheirPlugin` fails when a mover has no notice in its
code.

### Which code actually runs

Two cases decide it:

- **Moved:** the user moved the subscription onto its plugin, from the
  editor's "Move to plugin" (or `provider.Adopt`). Its `migrations.json`
  state is `plugin` (`provider.Moved(id)`). A new user never sees a
  deprecated built-in: the Add sheet leaves one with no account out
  (`unusedSub` in app.js), so it is installed from the Plugins page. A user
  who installs the plugin themselves is moved too
  (`provider.HandOver`): at once when the built-in has no accounts, from the
  gateway's hourly loop (`KeepRetiringMoved`) when it has, unless the
  plugin is signed in under its own `-plugin` id already. Until
  then the Add sheet shows the plugin's tile only (`replacedSub` in app.js).
  Since 10-16 the built-ins are being retired: the hourly loop's
  `MoveRetiring` moves every subscription with a mover that still has
  built-in accounts, a user who moved back included, and there is no way
  back. Turning the plugin off turns the subscription off with it; removing
  it records `removed` (accounts kept with the plugin's sign-ins), and
  installing it again gives the subscription back.
- **Not moved:** the user still has accounts from the built-in: the move
  hasn't run yet, or it failed (tried again after six hours). Nothing
  serves them until it runs.
- **Retired:** the built-in's code is gone (`retiredBuiltins` in
  `internal/provider/migrate.go`; `provider.BuiltinRetired(id)`). The
  plugin serves it, moved or not. Accounts not moved yet are served by
  nothing; a line over the Providers list says so, with why and a Move
  (`providers.unmoved`, `unmovedLine` in app.js). With no row of its own,
  the Add sheet leaves it to the Plugins page (`unusedSub`). Every
  subscription in the table above is retired (10-17; Antigravity 11-15);
  gates ask `provider.PluginServes(id)` (moved or retired). Gemini CLI
  (`gemini`) and the agy agent stay built in.
- **Antigravity's plugin is withdrawn for anyone new** (the owner, 11-15:
  正在使用的继续正常，加个提示，新用户不让下载): Google bans accounts it
  sees on Code Assist through Antigravity's own client. The built-in's code
  is still in the tree, but `googleLogins` lists nothing once the plugin
  serves it, so it asks Google for nothing; the mover reads
  `googleSavedLogins`. The plugin (0.2.1, the mover's min) serves as
  before for whoever has it, and the Providers page tells them the risk
  and points to Antigravity (agy TUI),
  `@magpie-community/opencode-agy-tui-auth`, the only plugin magpie
  suggests for Antigravity (the owner, 12-11; `withdrawn` in
  `/api/providers`). Antigravity (local agy CLI),
  `@magpie-community/opencode-agy-cli-auth`, isn't on npm: it is held
  back (`plugin.HeldBack`), so Discover lists it and Add installs it only
  for a user who has it listed, and the withdrawn plugin's accounts move
  into an agy-cli the user has, never one installed for the move
  (`provider.MoveToAgy`). `internal/plugin/testdata/npm_published.txt`
  lists the packages npm has, and the guard tests fail on a package
  magpie names that isn't there. `plugin.Add` turns it away
  for anyone who doesn't have it listed (`plugin.RefuseWithdrawn`); the
  mover installs it for the user's own accounts under
  `plugin.KeepWithdrawn`, and it left the registry. Don't offer it to
  anyone new. The built-in route's tests serve it again through
  `provider.AntigravityBuiltinForTest()` until its code is taken out
  (#6723).

The plugin does everything: sign-in, refresh, models, requests, usage and
errors. It runs in the plugin host (`internal/plugin`). The built-ins'
sign-in, models, usage and gateway translators are gone. What is left of
them in `internal/provider` (and `internal/qoder/endpoints.go`) reads the
built-in's saved accounts so the mover can carry them over. The gateway
sends every request to the plugin's fetch.

So a bug report about one of these subscriptions is usually about the
plugin:

1. Check whether the user's subscription is moved. A moved provider's row in
   `/api/providers` has `move.state == "plugin"`; the provider id is in
   `onPlugins`.
2. Fix the plugin in the community repo,
   [magpie-community/plugins](https://github.com/magpie-community/plugins)
   (`packages/<name>`, provider id = the built-in's id; checked out locally
   at `~/workspace/projects/magpie-commuity-plugins`). Publish a new version.
3. Raise the mover's `min` to that version. `keepMovedCurrent` then updates
   every moved user's plugin. Replace the comment beside `min` with what
   that version brings; don't prepend to the old one.

This magpie-side code still runs for moved subscriptions:

- the plugin host: `internal/plugin`, `host.js`;
- `internal/provider/plugins.go`, `plugin_usage.go` (`movedCards`) and
  `pluginsignin.go`;
- the move itself: `internal/provider/migrate*.go`;
- the GUI's plugin paths in `internal/gui/assets/app.js`: `subOf`,
  `pluginSubs` and `startPluginSignIn`.

The parity tests, `internal/gateway/plugin_*_test.go`, hold each plugin to
what its built-in did.
