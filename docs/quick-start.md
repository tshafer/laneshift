# Quick start

Requirements: PHP 8.2+, Laravel 11 or 12, Redis or the database session driver, and Rust and/or Go toolchains
for the lanes you use.

## 1. Install

```bash
composer require tomshafer/laneshift
php artisan laneshift:install
```

`laneshift:install` writes `config/laneshift.php`, scaffolds `lanes/rust` and `lanes/go`, and exports the
route map to `storage/laneshift/config.json`. See [Lane scaffolding](/features/scaffolding).

## 2. Declare a route

```php
// config/laneshift.php
'routes' => [
    ['path' => '/search*', 'lane' => 'rust'],
],
```

## 3. Run it

Start each piece in its own terminal:

```bash
php artisan serve                      # PHP on 127.0.0.1:8000
(cd lanes/rust && cargo run)           # Rust lane on 127.0.0.1:7001
(cd lanes/go && go run .)              # Go lane on 127.0.0.1:7002
laneshift-proxy --listen 127.0.0.1:8080 --config storage/laneshift/config.json --php http://127.0.0.1:8000
```

Open `http://127.0.0.1:8080`. `/search` is answered by Rust; everything else by Laravel.

Build the proxy once with `cd proxy && go build -o laneshift-proxy .`.

## 4. Check

```bash
php artisan laneshift:doctor
curl http://127.0.0.1:8080/__laneshift/health
```

The proxy's health endpoint aggregates every lane and returns 503 if any is down.

## Production proxy

If you would rather keep Caddy, Nginx or Traefik, generate rules instead of running the binary:

```bash
php artisan laneshift:proxy --target=caddy
```

See [Proxy rules](/features/proxy).

::: warning
Flags marked in [Commands](/reference/commands) are taken from the contract and may differ slightly from the
build you have. `php artisan laneshift:<command> --help` is authoritative.
:::
