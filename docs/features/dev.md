# Dev server

`php artisan laneshift:dev` starts `artisan serve`, every lane in use and the proxy with one multiplexed log. Each line is prefixed with the process name, `[php]`, `[rust]`, `[go]`, `[proxy]`.

<ClientOnly><DevLogPlayer/></ClientOnly>

Flags: `--no-serve` skips `artisan serve`, `--no-proxy` skips the proxy. Commands and working directories come from `dev` in `config/laneshift.php`.
