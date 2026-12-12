# Roadmap ideas: what to build next in laneshift

Research doc for round 4. Written 2026-12-11 against `main` plus the open PRs (#15 to #31) and the `ws8`/`ws9` branches. No product code here.

How to read it: section 1 is the situation, section 2 the ranked summary, section 3 the ideas in full (one block each), section 4 the ideas we should not build, section 5 the proposed workstreams. Effort is S (days), M (1–2 weeks of one agent), L (more). Contract sections are the ones in `ARCHITECTURE.md`.

**Evidence honesty.** Everything cited was returned by a web search in this session; I read two pages in full (Laravel's Rust announcement, Spatie's Go post) and otherwise worked from search summaries. I found **nothing citable from r/laravel, r/rust or r/golang** (the search tool returned no Reddit threads), so there are no Reddit links below. Where evidence is thin I say so. Several "laravel.com/go" and "laravel.com/rust" pages are Laravel's own new frameworks, which matter for positioning (section 1).

## 1. Where things stand

### What exists (from the repo)
Route map, proxy (shadow, canary + auto-rollback, response cache + tags, live console, SSE/WebSocket, edge rate limit, access log, bench), PHP commands (`install`, `doctor`, `make:lane`, `models`, `suggest`, `compose`, `dev`, `flags`, `canary`, `cache:forget`, `top`, `export-config`, `shadow:report`), shared sessions/CSRF/cache/locks/queue/Sanctum/rate limit/tracing/maintenance/flags, and (in flight) signed URLs, Crypt/Hash, validation, resources/pagination, storage, broadcasting, fallback lane (#31, feature 29), Inertia (`ws9-inertia`) and Livewire pins (`ws9-livewire`, feature 30).

### Land round 3 first (this outranks every idea below)
There are 14 open PRs, and the integration branch (`tshafer/ws10-integrate`, last commit "all finished PRs merged keep-both, does NOT compile yet") has not compiled. Several PRs were merged with "keep both sides" conflict resolution, and `d5e1c3c`/`545274c` already had to fix leftover conflict markers. Until `main` builds, runs `./run.sh` and passes `ws3-verify`'s crawl, new features stack more unverified code on a base nobody has seen green. Call this **Workstream 0** in section 5. It is not an "idea", but any ranking that puts new features above it would be dishonest.

### The landscape changed this week
- **Laravel Rust** went to public beta on 2026-12-01 ([announcement](https://laravel.com/blog/introducing-laravel-for-rust)); **Laravel Go** followed the next day ([announcement](https://laravel.com/blog/introducing-laravel-for-go)). Both are full frameworks (routing, validation, queues, mail, sessions, auth). The Rust post says nothing about running beside an existing PHP app.
- **Spatie** ported 44 packages to Go, including Permission, Media Library and Activitylog, and says "this is another set of packages you can choose from, not a reason to move an existing application" ([post](https://spatie.be/blog/weve-brought-our-packages-to-go)). These are "early releases".
- **Oxidize for Laravel** already ships a Rust crate that shares sessions, Sanctum, queue and rate limits with PHP ([docs.rs](https://docs.rs/oxidize-laravel)).
- A third-party package `chrisoprea/laravel-polyglot` claims canary and shadow between PHP, Laravel Go and Laravel Rust ([Packagist](https://packagist.org/packages/chrisoprea/laravel-polyglot)); I could not verify it.

What this means: "a Rust helper crate that reads Laravel sessions" is no longer a moat. The durable value is the **edge**: one proxy that does per-route lane choice, shadow-diff, canary with rollback, fallback, response cache and a live console, for **any** lane. A lane built on Laravel Rust or Laravel Go should be a first-class lane too (idea I-05). Nothing in the posts I read describes an incremental path from an existing PHP app, which is the gap laneshift fills. Both are betas ("APIs may change"), so adapters should be thin and pinned.

### What actually hurts, per the sources
1. **Measure before you rewrite.** Rewrite posts keep saying the headline numbers mislead: one author found the "18x" is largely framework overhead and measured Rust at about 2.7x PHP on a pinned core with identical JSON ([write-up](https://levelup.gitconnected.com/i-ran-the-same-json-route-in-php-node-go-and-rust-rust-won-by-2-7x-not-18x-034ade64a198)); another title claims a rewrite "cost us $180K" for 20% ([article](https://levelup.gitconnected.com/we-rewrote-our-api-in-rust-for-20-better-performance-it-cost-us-180k-52d37711ffb3)). A search summary advises profiling for N+1 queries and slow external calls first. A lane only helps CPU-bound or fan-out-bound routes, not DB-bound ones.
2. **Octane is the cheaper first step and has its own sharp edges.** Static and singleton state leaks between requests ([Laravel Octane docs](https://laravel.com/php/docs/octane), [Octane best practices](https://github.com/michael-rubel/laravel-octane-best-practices), [state-leak post](https://dev.to/gabrielanhaia/laravel-octane-and-hexagonal-what-long-lived-workers-actually-change-3j7m)). One team measured Octane/FrankenPHP and went back to PHP-FPM ([ma.ttias.be](https://ma.ttias.be/laravel-octane-vs-php-fpm-lessons-learned/)); classic FrankenPHP is about FPM speed and only worker mode is faster.
3. **Incremental beats big-bang.** Practitioners recommend migrating one endpoint at a time and diffing shadow traffic until diffs stop ([Strangler fig in Go](https://dev.to/gabrielanhaia/strangler-fig-in-go-migrating-a-monolith-without-a-big-bang-rewrite-1b4k), [Trendyol](https://medium.com/trendyol-tech/strangler-fig-pattern-safe-language-migration-in-action-fd195a62181f), [tap-compare](https://rednafi.com/system/tap-compare-testing/)). One summary notes a diff tool missed a timezone conversion bug; diffing is necessary, not sufficient. The failure mode is the strangler that never strangles (traffic never actually moves).
4. **Everything else in Laravel assumes PHP did the write.** Eloquent observers do not fire for writes made elsewhere ([model-caching package guidance](https://packagist.org/packages/mikebronner/laravel-model-caching)); queue workers are PHP-shaped, and the non-PHP queue bridges that exist are small or early ([Fly.io on queues with other languages](https://fly.io/laravel-bytes/queues-with-other-languages/), [laravel-go-bridge](https://packagist.org/packages/sandermuller/laravel-go-bridge)).
5. **Rewrites are mostly about the request lifecycle** (routing, middleware, validation), not the language ([Danny van Kooten](https://dannyvankooten.com/laravel-to-golang/); summary of other sources). laneshift already contains the lifecycle pieces; the missing part is helping people *port* them and *verify* the port.

### Gaps visible in our own docs
- `docs/compatibility.md`: "Middleware does not run for lane routes... anything else (policies, custom middleware) is yours." That is the biggest hole.
- Same file: Rust adds both the Redis connection prefix and the cache prefix, while Go and the proxy use one prefix you give them. A silent cross-lane mismatch waiting to happen.
- `proxy/config.go` models each lane as a single `*url.URL`: no multiple instances per lane, so no horizontal scale or rolling deploy of a lane.
- Shadow is GET/HEAD only and diff rules are fixed (status, key-sorted JSON body, latency).
- Lane headers (`X-Laneshift-Lane`, request id) are plain headers; if a lane port is reachable directly, nothing authenticates the proxy. (As the contract describes it; I did not audit the lane code for extra checks.)
- Doctor cannot tell you which installed packages (Nova, Horizon, Cashier...) have routes that must stay on PHP.

## 2. Summary table (ranked by value / effort)

| Rank | ID | Idea | Effort | Risk | Needs |
|---|---|---|---|---|---|
| 1 | I-01 | **Pin-list for ecosystem packages** (Nova, Horizon, Telescope, Pulse, Cashier webhooks, Socialite, Fortify/Breeze/Jetstream, Filament) detected from `composer.lock`, wired into doctor/suggest | S | Low | Livewire pins (feature 30) |
| 2 | I-02 | **Doctor hardening**: prefix mismatch check, UTC check, `export-config --check` for CI, secure-defaults audit | S | Low | none |
| 3 | I-03 | **"Will a lane even help?"** in `suggest`: SQL/external-call share of PHP time, middleware parity report per route | S/M | Low | shadow report |
| 4 | I-04 | **PHP callbacks (reverse bridge)**: a lane enqueues named PHP handlers for mail, notifications, Scout indexing, observers/events | M | Medium | §7 |
| 5 | I-05 | **Lane conformance kit** (contract tests any lane or adapter runs), then thin **Laravel Rust/Go adapters** | M, then M | Medium | §3 §6 §7 §11 |
| 6 | I-06 | **FormRequest rules to lane validator** generator | S/M | Low | §26 |
| 7 | I-07 | **Parity harness**: same Pest/PHPUnit HTTP tests against PHP and the lane over real HTTP | M | Medium | I-05 |
| 8 | I-08 | **Shadow v2**: normalizers/ignore rules (timestamps, ids, ordering), per-route diff report, CI exit code | S/M | Low | §9 |
| 9 | I-09 | **Prometheus `/metrics` + Grafana dashboard JSON** from the stats the console already has | S | Low | §23 |
| 10 | I-10 | **Upstream pools**: several instances per lane, health-gated, with drain and readiness (`/__laneshift/ready`) | M | Medium | §19 |
| 11 | I-11 | **Canary ladder**: scripted 1/5/25/100 promotion with health and diff gates | S | Low | §21 |
| 12 | I-12 | **Signed proxy-to-lane headers** (lanes refuse requests that did not come from the proxy) | S/M | Low | §1 headers |
| 13 | I-13 | **Models v2**: soft deletes, `$hidden`, timestamps/casts correct by default | S | Low | §8 |
| 14 | I-14 | **CI template** (`laneshift:ci`): build lanes, doctor, parity, shadow smoke, bench regression | S | Low | I-02, I-07 |
| 15 | I-15 | **`laneshift:port <route>` context pack** for the user's own coding agent (no LLM inside laneshift) | S/M | Low | I-03, I-06 |
| 16 | I-16 | Real-traffic replay load test (`laneshift-bench --replay`) | M | Low | access log |
| 17 | I-17 | Cost/perf report ("what this route saved") | S/M | Low | bench, shadow |
| 18 | I-18 | Spatie-Permission-compatible `can()` in lanes (read DB grants) | M | Medium | none |
| 19 | I-19 | Kubernetes manifests / Helm chart from the route map | M | Medium | I-10 |
| 20 | I-20 | Lane config hot-reload + `export-config` secret sync | S | Low | §1 |
| 21 | I-21 | Pulse card for lane stats | S/M | Low | §23, I-09 |
| 22 | I-22 | Localized validation messages (`lang` export) | S | Low | §26 |
| 23 | I-23 | Tenancy resolver (stancl/tenancy style) | L | High | none |
| 24 | I-24 | Passport (JWT) verification | M | Medium | none |
| 25 | I-25 | Octane/FrankenPHP as a documented rung and compose option | S | Low | compose |
| 26 | I-26 | Response-shape inference from the shadow log (structs from real JSON) | M | Medium | I-08 |

Items 1 to 15 are the proposed round 4. Anything below 15 is "good, later". Section 4 lists what I would not build.

## 3. The ideas

### I-01 Pin list for the Laravel ecosystem
- **Pitch:** Detect installed packages that own routes and keep those routes on PHP, automatically.
- **Who:** Anyone with Nova, Horizon, Telescope, Pulse, Filament, Cashier, Socialite, Fortify, Breeze or Jetstream, i.e. most real apps.
- **Evidence:** Social login keeps its OAuth state in the session and uses a fixed `/auth/{provider}/callback` registered with the provider ([Laravel Go social-login docs](https://laravel.com/go/docs/social-login), [Socialite](https://laravel.com/docs/socialite)); Stripe signature checking needs the unmodified raw body ([Stripe docs](https://docs.stripe.com/webhooks/signature)), exactly the thing a proxy hop or a hurried lane can break; Pulse and Horizon are PHP dashboards. The Livewire pins already prove the pattern.
- **How:** `src/Suggest/Ranker.php` and `DoctorCommand.php` read `composer.lock`, map known packages to path globs (a table in `src/Pins/Known.php`), and (a) refuse or warn when a route-map entry overlaps one, (b) add pins through the feature-30 mechanism. Contract: extend §30 with "known pins"; no wire change.
- **Effort/risk:** S / Low. The table goes stale; version it and let users override.
- **Won't do:** Re-implement any of these packages in a lane.

### I-02 Doctor hardening
- **Pitch:** Catch the silent cross-lane mismatches before production does.
- **Who:** Every adopter; first-hour experience.
- **Evidence:** Our own `compatibility.md` (prefix rules differ between Rust and Go/proxy; key rotation in one place logs everyone out of a lane; Sanctum compares UTC). Laravel date handling is a classic trap: Eloquent converts to app timezone and drops zone info ([Laracasts](https://laracasts.com/discuss/channels/laravel/timezone-issues-when-storing-datetime-attributes)).
- **How:** `DoctorCommand`: (1) write a canary key through PHP's cache, read it through each lane's `/__laneshift/health?probe=...` or a new `/__laneshift/selftest` that reads a key by the lane's own prefix logic, so prefix drift shows as a failure; (2) check `app.timezone` is `UTC` or warn; (3) `export-config --check` exits non-zero if the file is stale (CI); (4) secure defaults: lane ports bound to loopback unless compose, console token set when not loopback, `config.json` mode 0600, `APP_DEBUG` off in the lane env. Contract: §10 gains a self-test endpoint.
- **Effort/risk:** S / Low.
- **Won't do:** Auto-fix anything; doctor reports only.

### I-03 "Will a lane even help?" in `suggest`
- **Pitch:** Tell people when *not* to port a route, and what in PHP will not come with it.
- **Who:** Everyone deciding what to migrate; this is the antidote to the "$180K for 20%" story.
- **Evidence:** the rewrite-cost and 2.7x-vs-18x posts in section 1; Amdahl is on your side only for CPU-bound routes.
- **How:** A tiny PHP middleware/listener (opt-in, `laneshift:profile on`) records per-route DB time, query count, outbound HTTP time via `DB::listen` and `Http` events, and appends to the shadow/profile JSONL. `Ranker` then shows "p95 410 ms, 82% SQL: a lane is unlikely to help; fix N+1 or try Octane". Same command lists each route's middleware and marks which ones laneshift mirrors (`auth:sanctum`, `throttle`, `web` session, maintenance) and which it does not (custom, `can:`, `verified`, `signed` is mirrored after feature 24). Contract: `suggest` JSON gains `sql_share`, `unmirrored_middleware`.
- **Effort/risk:** S/M / Low. Profiling has overhead; sampled and off by default.
- **Won't do:** Auto-port or auto-edit routes.

### I-04 PHP callbacks (reverse bridge)
- **Pitch:** A lane does the hot path, then asks PHP to do the Laravel-shaped side effects.
- **Who:** Teams whose "slow endpoint" also sends mail, fires notifications, indexes into Scout, or must fire an Eloquent observer.
- **Evidence:** Observers only fire for writes made through Eloquent in PHP ([guidance](https://packagist.org/packages/mikebronner/laravel-model-caching)); today the queue bridge (§7) goes PHP-to-lane-worker well but a lane cannot cleanly say "run Laravel's `Mail`/`Notification`/`Searchable` for this". The existing non-PHP queue bridges are small or early ([Fly.io](https://fly.io/laravel-bytes/queues-with-other-languages/)). This one mechanism covers Mail, Notifications, Scout (`searchable()`), Cashier follow-ups and model events.
- **How:** New PHP class `Laneshift\Bridge\RunPhpCallback` (a normal Laravel job) plus config `laneshift.callbacks = ['send-welcome' => App\Laneshift\SendWelcome::class, ...]` (an **allowlist**: lanes send a name and JSON args, never a class name). Lane API `Callback::dispatch(name, args, delay)` in Rust (`queue.rs`) and Go (`queue.go`) writes a standard Laravel payload that the stock `queue:work` and Horizon run, so failed jobs, retries and Horizon visibility come free. Optional `Callback::model_event(model, "updated", id)` calls a registered handler that loads the model and `event(...)`s the observers. Contract: new section "PHP callbacks", extends §7.
- **Effort/risk:** M / Medium. Security is the risk: allowlist only, args validated by the handler, no serialized PHP objects crossing the boundary.
- **Won't do:** Arbitrary method calls into PHP; synchronous PHP-from-lane RPC.

### I-05 Lane conformance kit, then Laravel Rust/Go adapters
- **Pitch:** One language-neutral test suite that proves a lane honours the contract, so any stack can be a lane, including the new first-party ones.
- **Who:** Teams writing their own lane; people who adopt Laravel Rust/Go and want the edge features (canary, shadow, fallback) for them.
- **Evidence:** section 1; the Laravel posts describe full frameworks with sessions, queues, auth but no coexistence story. Spatie says its ports are not a reason to move an existing app.
- **How:** `tests/Conformance/` (or `conformance/`): a black-box runner that, given a lane URL, a Redis and a DB, creates a PHP session/Sanctum token/cache entry/lock/rate-limit hit through the PHP side and asserts the lane reads and writes them identically (§3, §6, §7, §11, §12, §18); outputs a pass/fail table. Phase 2: `adapters/laravel-rust` and `adapters/laravel-go`, small packages that map their session/cache/queue config onto the contract keys. Do phase 2 only after reading their real APIs; both are betas.
- **Effort/risk:** M for the kit, M for each adapter / Medium (beta APIs move).
- **Won't do:** Fork or vendor Laravel Rust/Go; compete with them as frameworks.

### I-06 FormRequest rules to lane validator
- **Pitch:** Generate the lane's validation from the PHP FormRequest so the two cannot drift.
- **Who:** Anyone porting a POST endpoint.
- **Evidence:** Contract §26 deliberately uses Laravel's rule strings, so most `rules()` arrays copy over unchanged; rewrites spend much of their time on request lifecycle ([van Kooten](https://dannyvankooten.com/laravel-to-golang/)).
- **How:** `laneshift:make:validator App\Http\Requests\StoreOrder rust|go` instantiates the request class's `rules()`, emits a rules map and `Validator::make(...)` call for `lanes/<name>/src/validators/`. Rule objects, closures and `Rule::unique()->ignore()` become `// TODO(laneshift): not portable` with the original PHP source in a comment. Parity check via I-07.
- **Effort/risk:** S/M / Low.
- **Won't do:** Translate arbitrary `Rule` classes or `authorize()` bodies.

### I-07 Parity harness
- **Pitch:** Run the same HTTP tests against PHP and the lane and diff the results.
- **Who:** The person who has to sign off the cutover.
- **Evidence:** Shadow only covers GET and traffic you happen to have; the diff tools can miss things like timezone conversions (summary of [strangler fig sources](https://dev.to/gabrielanhaia/strangler-fig-in-go-migrating-a-monolith-without-a-big-bang-rewrite-1b4k)). Design constraint: Laravel's built-in HTTP tests call the kernel in-process and never open a socket, so a harness that merely reuses them would not exercise the lane at all.
- **How:** `Laneshift\Testing\ParityTest` trait (Pest and PHPUnit) that sends each case with Guzzle/Laravel `Http` to the **proxy** twice, once with a header forcing `php` and once forcing the lane (a dev-only `X-Laneshift-Force-Lane`, honoured only on loopback), after seeding the DB in a transaction-free fixture. Compares status, headers allowlist, normalized JSON (shares normalizers with I-08). `php artisan laneshift:parity` runs the tagged tests. Needs the stack up (use `laneshift:dev`/compose).
- **Effort/risk:** M / Medium: stateful writes make parity tests order-dependent; scope v1 to idempotent GETs and POSTs against a throwaway DB.
- **Won't do:** A new test DSL; browser-level parity.

### I-08 Shadow v2
- **Pitch:** Make shadow diffs trustworthy and CI-gatable.
- **Who:** Same as I-07, for real traffic.
- **Evidence:** diffs must reach zero before cutover ([sources](https://dev.to/gabrielanhaia/strangler-fig-in-go-migrating-a-monolith-without-a-big-bang-rewrite-1b4k)); noisy diffs (timestamps, ids, ordering) get ignored, then real bugs hide; timezone bug example above.
- **How:** Route option `shadow: {ignore: ["$.data[*].created_at", "$.meta.request_id"], sort: ["$.data"], tolerance_ms: ...}` in `proxy/shadow.go`, JSONPath-lite; `laneshift:shadow:report --fail-on-diff=0.5%` exits non-zero for CI; groups diffs by cause. Contract: extend §9 and §1 `shadow` shape. Still GET/HEAD only.
- **Effort/risk:** S/M / Low.
- **Won't do:** Shadow writes (POST/PUT/DELETE); replaying them risks duplicate side effects. Offer I-07 for write paths instead.

### I-09 Prometheus metrics and Grafana dashboard
- **Pitch:** `/__laneshift/metrics` plus a dashboard JSON, so ops teams see lanes next to everything else.
- **Who:** Anyone running Prometheus (many Laravel shops do; there are many exporter packages, e.g. [hans-thomas](https://packagist.org/packages/hans-thomas/laravel-prometheus-exporter), [Spatie's guide](https://spatie.be/index.php/docs/laravel-prometheus/v1/setting-up-prometheus-and-grafana/introduction)).
- **How:** The proxy already computes the §23 stats; add a text-format endpoint (same loopback/token access), labels `lane`, `route` (the route-map pattern, not the raw URL, to keep cardinality bounded), `status_class`; histograms for latency; counters for shadow diffs, canary state, cache hits. Ship `docs/public/grafana/laneshift.json`. Contract: §23 addendum.
- **Effort/risk:** S / Low. Hand-rolled text format, no new dependency.
- **Won't do:** Per-user labels; a bundled Prometheus/Grafana.

### I-10 Upstream pools, drain and readiness
- **Pitch:** More than one instance per lane, removed from rotation before deploys.
- **Who:** Anyone past one box; also the prerequisite for blue/green and K8s.
- **Evidence:** `proxy/config.go` holds one URL per lane. Kubernetes does not give zero downtime without readiness probes ([overview](https://www.qovery.com/blog/how-to-achieve-zero-downtime-application-with-kubernetes)); Laravel apps commonly add drain-style readiness ([laravel-readiness](https://packagist.org/packages/nickaguilarh/laravel-readiness), [Laravel News](https://laravel-news.com/laravel-health-kubernetes-prometheus)).
- **How:** `lanes.rust.urls: [...]` (keep `url` as shorthand), round-robin with passive and active health checks against `/__laneshift/health` (already required), `/__laneshift/ready` returning 503 while draining, `POST /__laneshift/drain/<lane>/<url>` on the console API. Fallback lane (feature 29) already has a health gate; reuse it. Contract: §1 and §19.
- **Effort/risk:** M / Medium: in-flight streams and WebSockets on a draining upstream.
- **Won't do:** A service-discovery system; DNS-based discovery beyond resolving each URL.

### I-11 Canary ladder
- **Pitch:** `laneshift:canary ramp products 1,5,25,100 --hold=30m --gate=diff<0.1%,5xx<0.5%`.
- **Who:** Teams that find manual `set` and `promote` error-prone.
- **Evidence:** the "strangler that never strangles" failure; ramping is the part people skip.
- **How:** PHP command that drives the existing Redis hash fields (§21): set percent, wait, read the proxy's counters, advance or roll back. No proxy change beyond exposing the counters it already tracks.
- **Effort/risk:** S / Low.
- **Won't do:** A scheduler daemon; run it from CI or `cron`.

### I-12 Signed proxy-to-lane headers
- **Pitch:** A lane can prove a request came from the proxy.
- **Who:** Anyone whose lane port is reachable besides the proxy (compose networks, Kubernetes, misconfigured `0.0.0.0`).
- **Evidence:** Lanes trust `X-Laneshift-Lane`, request id and forwarded headers; `compose` sets `HOST=0.0.0.0` for lanes. This is a design observation, not from a source.
- **How:** Proxy adds `X-Laneshift-Signature: hmac_sha256(request_id|lane|timestamp, LANESHIFT_SECRET)`; lane helpers verify and 403 when `LANESHIFT_REQUIRE_SIGNATURE=1`. Secret derived from `APP_KEY` by default so no new config. Contract: §1.
- **Effort/risk:** S/M / Low. Off by default.
- **Won't do:** mTLS.

### I-13 Models v2
- **Pitch:** Generated models that respect soft deletes, hidden attributes and casts.
- **Who:** Everyone using `laneshift:models`.
- **Evidence:** Eloquent semantics that a raw `SELECT` silently ignores (soft-deleted rows, `$hidden` fields leaking into JSON). Cast and timezone handling is a known trap ([Laracasts](https://laracasts.com/discuss/channels/laravel/timezone-issues-when-storing-datetime-attributes)).
- **How:** `ModelsCommand` reads `SoftDeletes` usage, `$hidden`, `$casts`, global scopes (warn only) and emits query helpers that add `deleted_at IS NULL`, `omit`/`json:"-"` tags, and UTC-explicit timestamps. Contract: §8 addendum.
- **Effort/risk:** S / Low.
- **Won't do:** Re-implement Eloquent relations or scopes.

### I-14 CI template
- **Pitch:** `laneshift:ci github` writes a workflow that builds lanes, runs doctor, parity and a shadow smoke, and fails on bench regression.
- **Who:** Teams who want the guardrails from the first PR.
- **Evidence:** none specific; it is packaging of I-02/I-07/I-08. Honest rating: convenience, not a differentiator.
- **How:** `src/Commands/CiCommand.php` + stubs.
- **Effort/risk:** S / Low.
- **Won't do:** Support every CI vendor; GitHub Actions first.

### I-15 Port context pack
- **Pitch:** `laneshift:port /api/orders/{id}` collects everything a coding agent needs to write the lane handler, and the parity test to check it.
- **Who:** Developers already using an AI agent; what the "port this controller" assistant idea becomes when the product does not embed a model.
- **Evidence:** thin. Rewrites are request-lifecycle translation ([van Kooten](https://dannyvankooten.com/laravel-to-golang/)), and a pack removes the lookup work; there is no evidence people want a hosted converter. Treat as an experiment.
- **How:** Resolve the route to controller, FormRequest (I-06 output), API Resource, models (generated structs), middleware list (I-03), recorded sample responses from the shadow/access log, and the contract sections that apply; write `lanes/<name>/PORT.md` plus a parity test skeleton (I-07).
- **Effort/risk:** S/M / Low (no model calls, deterministic).
- **Won't do:** Call an LLM from laneshift; promise correct generated code.

### I-16 Traffic replay for load tests
- **Pitch:** Replay yesterday's GETs from the access log at N times speed against PHP vs the lane.
- **Evidence:** benchmark skepticism above; synthetic one-endpoint benches overstate gains.
- **How:** `laneshift-bench --replay access.jsonl --speed 5 --lane rust`, reusing `proxy/cmd/bench`. GET only; redact queries (already redacted in log, so replay uses path only; document that).
- **Effort/risk:** M / Low. **Won't do:** replay writes or authenticated sessions.

### I-17 Cost/perf report
- **Pitch:** One page per migrated route: p95 before/after, shadow diff rate, CPU saved.
- **Evidence:** the cost-vs-gain posts; internal justification matters.
- **How:** `laneshift:report` joins shadow report, bench JSON and console stats into Markdown. **Effort:** S/M. **Risk:** numbers get over-read; label methodology. **Won't do:** dollar estimates without user-supplied instance prices.

### I-18 Spatie-compatible permission checks
- **Pitch:** `can("edit posts")` in a lane reading `roles`/`permissions` tables.
- **Who:** Apps using Spatie Permission (very common).
- **Evidence:** Spatie's own Go port deliberately reads current grants on each check rather than trusting a cached copy ([Spatie Go cache docs](https://spatie.be/docs/laravel-permission-go/v1/advanced-usage/cache)); the PHP package caches under `spatie.permission.cache` ([cache docs](https://spatie.be/docs/laravel-permission/v6/advanced-usage/cache)). Policies in general cannot be mirrored; this subset can.
- **How:** Rust/Go `Permissions::user_can(user_id, name, guard)` reading the pivot tables, with an opt-in read-through of the PHP cache key. Gates/Policies stay in PHP; document the pattern "lane checks coarse permission, calls I-04 callback for fine-grained policy".
- **Effort/risk:** M / Medium (teams customise table names, teams/multi-tenant mode). **Won't do:** Gates, Policy classes, `Gate::before`.

### I-19 Kubernetes manifests / Helm
- **Pitch:** `laneshift:compose --target=k8s`.
- **Evidence:** Laravel-on-K8s demos exist ([renoki-co/laravel-helm-demo](https://www.github.com/renoki-co/laravel-helm-demo)); evidence that *laneshift users* need it is thin (compose generator covers the first step).
- **How:** Deployments per lane with readiness on `/__laneshift/ready` (I-10), proxy as Deployment or sidecar. **Effort:** M. **Risk:** maintenance surface vs value. **Won't do:** operators or CRDs. Do it after I-10 and only on demand.

### I-20 Config sync and hot reload
- **Pitch:** Lanes pick up a new `config.json` (route map, disks, keys) without restart; one command to push it.
- **Evidence:** `compatibility.md` key-rotation warning. **How:** watch file mtime or SIGHUP in the helper layers; `export-config --check` from I-02. **Effort:** S. **Risk:** half-applied config; swap atomically. **Won't do:** a secret manager.

### I-21 Pulse card
- **Pitch:** Lane RPS/p95/diff rate as a Pulse card.
- **Evidence:** Pulse supports custom cards ([Fly.io guide](https://www.fly.io/laravel-bytes/custom-laravel-pulse-cards/)) and its slow-requests card only sees requests that reach PHP ([Pulse docs](https://laravel.com/docs/12.x/pulse)). **How:** Livewire card polling the console stats. **Effort:** S/M. **Risk:** couples us to Pulse internals. Low priority next to I-09.

### I-22 Localized validation messages
- **Pitch:** Export `lang/*/validation.php` for the app locale. **Evidence:** §26 ships English only. **How:** `export-config` adds `lang`; validators pick by `Accept-Language`/session locale. **Effort:** S. **Risk:** low. Do when a user asks.

### I-23 Tenancy resolver
- **Pitch:** Lane resolves the tenant (host to DB) like stancl/tenancy. **Evidence:** I found no documentation of a non-PHP consumer of [stancl/tenancy](https://packagist.org/packages/stancl/tenancy). **Effort:** L, **risk:** High: many modes (single DB, multi-DB, domain, path). **Recommendation:** document "pin tenant-aware routes to PHP" and revisit on request.

### I-24 Passport JWT
- **Pitch:** Verify Passport access tokens in a lane. Sanctum covers most API auth; Passport is OAuth server use. **Effort:** M, risk Medium (key handling, revocation table). On request only.

### I-25 Octane/FrankenPHP as a rung
- **Pitch:** Make "try Octane first" a documented, one-flag option, and let the PHP lane itself run under Octane.
- **Evidence:** the Octane posts and the team that went back ([ma.ttias.be](https://ma.ttias.be/laravel-octane-vs-php-fpm-lessons-learned/)); Octane's state-leak guidance ([docs](https://laravel.com/php/docs/octane)). Honest positioning: Octane is sometimes the right answer and laneshift should say so.
- **How:** `compose` option `php.runtime: fpm|octane`, doctor warns about `static` state in `app/` (grep, advisory), a doc page "the ladder: fix N+1, Octane, lane". **Effort:** S. **Won't do:** manage Octane.

### I-26 Response shape inference
- **Pitch:** Infer a Go/Rust struct from real PHP JSON in the shadow log. **Evidence:** none direct; API Resources are arbitrary PHP so static analysis is brittle, sampling is robust. **Effort:** M. **Risk:** optional fields, polymorphism. After I-08.

## 4. Ideas that sound cool and that I would not build

- **VS Code extension / LSP.** No evidence anyone wants it. PHP and Go/Rust each have good editors; the pain is semantic (parity), not editing.
- **Laravel Herd / Valet integration.** Paddock already covers local https for this project; the Sail path is covered by compose. Add one docs recipe, not an integration.
- **A hosted or embedded "convert my controller" AI.** Unverifiable output, liability when wrong; I-15 is the sober version.
- **Lanes for Nova, Filament, Telescope, Horizon, Pulse, Socialite, Cashier, Fortify/Breeze/Jetstream.** Low traffic or correctness-critical; pin them to PHP (I-01).
- **A WAF or generic security rules engine.** Cloudflare, nginx and ModSecurity exist. We should only do secure defaults (I-02) and signed headers (I-12). The proxy's rate limit and header hygiene stay as they are.
- **General Policy/Gate translation.** Policies are arbitrary PHP. Mirror a coarse permission table (I-18) and call PHP for the rest (I-04).
- **Shadowing writes.** Duplicate side effects. Use parity tests against a throwaway DB instead.
- **Own queue dashboard replacing Horizon.** Lane jobs that go through I-04 show up in Horizon for free. A small queue-depth line in `laneshift:top` is enough.
- **Telescope integration.** Nothing credible to show; tracing (§13) already exports OTLP.
- **Blue/green orchestration platform.** Upstream pools, drain, ladder (I-10, I-11) give 90% without a deploy system.

## 5. Proposed round 4 workstreams

Style follows the "Round 3 ownership" section of `ARCHITECTURE.md`: each stream stays in its own directories, contract edits go in their own commit. I could not find the earlier machine assignments in the repo, so **owner machine is my suggestion**: *laptop* for PHP, docs and interactive work; *mac mini* for anything that compiles Rust/Go for long, runs Docker, or benchmarks.

| Stream | Scope (ideas) | Owns | Machine | Depends on |
|---|---|---|---|---|
| **ws0-land** | Make `main` build and pass: fix integrate5, merge round-3 PRs in order, re-run ws3-verify | repo-wide, conflict resolution only | mac mini | none; blocks everything |
| **ws12-guard** | I-01 pins from composer.lock, I-02 doctor hardening, I-20 `export-config --check`, I-25 doc + compose flag | `src/Commands/Doctor*`, `src/Pins/`, `src/Compose/` | laptop | ws0; feature 30 pins |
| **ws12-suggest** | I-03 profile + middleware report, I-15 port pack | `src/Suggest/`, `src/Shadow/`, `src/Commands/Suggest*`, `src/Commands/Port*` | laptop | ws0 |
| **ws13-gen** | I-06 validator generator, I-13 models v2 | `src/Commands/Models*`, `src/Commands/MakeValidator*`, `stubs/` | laptop | ws0 |
| **ws13-bridge** | I-04 PHP callbacks (contract section + PHP job + Rust and Go APIs) | `src/Bridge/`, `crates/laneshift/src/queue.rs`, `go/queue.go`, contract | mac mini | ws0 |
| **ws14-edge** | I-10 pools/drain/ready, I-09 metrics + Grafana JSON, I-11 ladder (PHP side), I-12 signed headers (proxy side) | `proxy/`, `src/Commands/CanaryCommand.php` | mac mini | ws0 |
| **ws14-shadow** | I-08 shadow v2 (normalizers, `--fail-on-diff`) | `proxy/shadow.go`, `src/Shadow/` | mac mini | ws14-edge merged (same `proxy/` dir) |
| **ws15-conform** | I-05 conformance kit, I-07 parity harness, I-14 CI template | `tests/Conformance/`, `src/Testing/`, `src/Commands/CiCommand.php` | mac mini | ws13-bridge (so the kit covers callbacks), ws14-edge (force-lane header) |
| **ws16-adapters** (spike) | I-05 phase 2: read Laravel Rust/Go APIs, prototype one adapter, write findings | `adapters/` (new) | mac mini | ws15-conform |
| **ws17-docs** | Docs pages, demo pages, site cards for everything merged (one page per feature, like rounds 2 and 3) | `docs/`, `site/`, `demo/` | laptop | everything above, last |

Suggested order: ws0, then ws12-guard, ws12-suggest and ws13-gen in parallel (all PHP, laptop, low conflict), with ws13-bridge and ws14-edge in parallel on the mac mini, then ws14-shadow, ws15-conform, ws16-adapters, ws17-docs.

If only three things get built: **I-01 + I-02** (cheap, remove foot-guns), **I-03** (positions laneshift as the honest tool), **I-04** (turns "lane cannot do mail/observers/Scout" into "lane does the hot path, PHP does the rest").

## 6. Contracts (feature 31) and I-05 / I-06 / I-08

Feature 31 (`docs/features/contracts.md`) was built after this list and overlaps three of its ideas.

- **I-06 (FormRequest rules to lane validator) is the same idea inverted.** There, the PHP FormRequest is the source and a generator copies its rules to the lane. With a contract the rules live in the contract (`#[Field(rules: ...)]`, §26 strings), and the FormRequest is what gets *generated* (`app/Http/Requests/Contracts/*`), next to the Rust and Go validation. Nothing can drift because nothing is copied by hand. I-06 is still worth building as `laneshift:make:validator`: it imports a **legacy** FormRequest into a first draft of a contract, for routes that predate one.
- **I-05 (conformance kit).** `laneshift:contracts:test` is a per-operation conformance suite: the same fixtures, sent to PHP and every lane over real HTTP via the forced-lane header (`X-Laneshift-Force-Lane`, only with `allow_force_lane`, loopback, no forwarding headers). That covers application behaviour of *our own* operations. I-05's black-box checks of the shared-state contract (sessions, cache keys, locks, queue, Sanctum, rate limit) are still needed; the runner and matrix output can be reused for them. I-07 (parity harness) reuses the same header and fixture format for routes that have no contract yet.
- **I-08 (shadow v2).** Fixtures carry `ignore` paths in JSONPath-lite (`$.id`, `$.data[*].created_at`), implemented in `src/Contracts/Normalize.php`. That is the normalizer I-08 asks for. Port the same syntax into `proxy/shadow.go` rather than inventing a second one, so the same ignore list can serve a fixture and a shadowed route.
- **Not covered by contracts:** streaming, non-JSON bodies, and client generation (see "Compared with RPC tools" on the feature page).
