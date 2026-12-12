# Migration guide

Move one route at a time. Never rewrite and cut over in one step.

## 1. Pick a route
Choose a read-mostly GET endpoint with clear inputs and outputs. Avoid anything with side effects first. Let the app rank its own routes:
```bash
php artisan laneshift:suggest --limit=10
```
See [make:lane and suggest](/features/make-lane#laneshift-suggest) for how the score is built.

## 2. Check the foundation
```bash
php artisan laneshift:doctor
```

## 3. Implement it in the lane
```bash
php artisan laneshift:make:lane rust reports --route='/reports/*'
```
Port the handler. Use the shared [session](/features/sessions), [cache](/features/cache) and [models](/features/models) so behavior matches. Keep JSON deterministic. Middleware does not follow the route, so carry over what the PHP route had: [Sanctum](/features/sanctum) for `auth:sanctum`, [rate limiting](/features/rate-limit) for `throttle`, [maintenance mode](/features/flags-maintenance) for `down`, and [tracing](/features/tracing) so one request id spans both tiers. Streaming responses need no change ([SSE and WebSocket](/features/streaming)).

## 4. Shadow it
```php
['path' => '/api/v2/reports*', 'lane' => 'rust', 'shadow' => true],
```
```bash
php artisan laneshift:export-config
```
Traffic is served from the lane, and a sample is replayed to PHP and diffed ([details](/features/shadow)). Let it soak, then:

```bash
php artisan laneshift:shadow:report
```

## 5. Fix mismatches
Typical causes: key ordering in non-JSON output, timestamps, float vs decimal strings, trailing whitespace, differing default headers. Fix in the lane, rerun.

## 6. Cut over
When status and body matches are near 100% and latency is better, remove `'shadow' => true`. Measure the gain with [`laneshift-bench`](/features/bench) rather than guessing. If a problem appears, delete the rule: PHP serves the route again with no deploy of the lane.

## 7. Repeat
Writes (POST/PUT/DELETE) are never shadowed. Port them last, behind a [feature flag](/features/flags-maintenance) rollout (`laneshift:flags set reports 10`), and verify CSRF with `verify_csrf` / `VerifyCSRF`.

## 8. Ship it
Run the same stack in containers with [`laneshift:compose`](/features/compose), and keep `laneshift:doctor` in your deploy script.
