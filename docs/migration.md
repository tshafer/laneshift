# Migration guide

Move one route at a time. Never rewrite and cut over in one step.

## 1. Pick a route
Choose a read-mostly GET endpoint with clear inputs and outputs. Avoid anything with side effects first.

## 2. Check the foundation
```bash
php artisan laneshift:doctor
```

## 3. Implement it in the lane
Port the handler. Use the shared [session](/features/sessions), [cache](/features/cache) and [models](/features/models) so behavior matches. Keep JSON deterministic.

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
When status and body matches are near 100% and latency is better, remove `'shadow' => true`. If a problem appears, delete the rule: PHP serves the route again with no deploy of the lane.

## 7. Repeat
Writes (POST/PUT/DELETE) are never shadowed. Port them last, behind a feature rollout, and verify CSRF with `verify_csrf` / `VerifyCSRF`.
