# 10. Doctor

<ClientOnly><DoctorLab/></ClientOnly>

```bash
php artisan laneshift:doctor
```

Checks:

1. `config/laneshift.php` is valid
2. `APP_KEY` is present
3. the session driver is supported (`redis` or `database`)
4. columns of `failed_jobs`, `jobs`, `sessions`, `migrations`
5. every lane URL answers `GET /__laneshift/health` with `{"ok":true,"lane":"…"}`
6. generated proxy rules match the route map

The exit code is non-zero if any check fails, so it works in CI and deploy scripts:

```bash
php artisan laneshift:doctor || exit 1
```

See [Troubleshooting](/troubleshooting) for what each failure means.
