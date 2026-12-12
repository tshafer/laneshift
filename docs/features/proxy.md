# 4. Proxy rules

<ClientOnly><ProxyRulesGenerator/></ClientOnly>

Two ways to route traffic. Both read the same route map.

## laneshift-proxy (recommended)

```bash
laneshift-proxy --listen 127.0.0.1:8080 \
  --config storage/laneshift/config.json \
  --php http://127.0.0.1:8000
```

It hot-reloads on config change, never drops to an invalid config, falls back to PHP, and supports [shadow requests](/features/shadow). Flags are in the [command reference](/reference/commands#laneshift-proxy).

## Caddy, Nginx, Traefik

```bash
php artisan laneshift:proxy --target=caddy   # or nginx, traefik
```

::: code-group
```caddy [Caddy]
@search path /search*
reverse_proxy @search 127.0.0.1:7001
reverse_proxy 127.0.0.1:8000
```
```nginx [Nginx]
location ~ ^/search { proxy_pass http://127.0.0.1:7001; }
location /          { proxy_pass http://127.0.0.1:8000; }
```
```yaml [Traefik]
http:
  routers:
    search: { rule: "PathPrefix(`/search`)", service: rust }
  services:
    rust: { loadBalancer: { servers: [{ url: "http://127.0.0.1:7001" }] } }
```
:::

Generated snippets cannot do shadow requests, and non-prefix globs are approximated. `laneshift:doctor` reports when the generated rules are out of sync with the route map.
