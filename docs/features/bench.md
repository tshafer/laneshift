# 14. Benchmarks

<ClientOnly><BenchChart/></ClientOnly>

`laneshift-bench` measures one endpoint implemented in every lane, through the proxy and (with `--direct`) straight at each lane, and writes `docs/bench/results.json`. The tables below are rendered from that file when the docs are built. Nothing on this page is typed by hand: re-run the tool, rebuild, and the numbers change.

## Run it

You need the proxy, the lanes and one endpoint that exists in each lane. The default path is `/lane/{lane}/products`, where `{lane}` becomes `php`, `rust` and `go`, so the route map must send those paths to the matching lane (the `demo/` app does).

```bash
cd proxy && go build -o laneshift-bench ./cmd/bench
./laneshift-bench --base http://127.0.0.1:8080 --direct \
  --config /path/to/app/storage/laneshift/config.json \
  --duration 5s --warmup 1s --concurrency 1,16,64 \
  --notes "php artisan serve, rust release build, go build, one laptop" \
  --out ../docs/bench/results.json
```

Before measuring, the tool probes each lane and checks the `X-Laneshift-Lane` response header, so a row is only recorded for the lane that really answered. Each row also records `php_server`, the `X-Laneshift-Php-Server` header the PHP lane answered with (`demo/run.sh` sets it from `PHP_SERVER=artisan|fpm|octane`), so the numbers say which PHP server was measured; a lane that does not send it is recorded as not recorded. `--direct` also needs the lane URLs, from `--config` (and `--php` for PHP). Flags are listed in the [command reference](/reference/commands#laneshift-bench).

::: warning Never hand-edit the file
`results.json` carries the machine, toolchains, commit and methodology next to the numbers. Editing one value breaks that link. The landing page and `/demo/bench` render the same file.
:::

<BenchResults />
