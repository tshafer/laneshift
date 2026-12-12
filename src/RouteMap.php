<?php

namespace Laneshift;

use InvalidArgumentException;

class RouteMap
{
    public const LANES = ['rust', 'go'];

    public function __construct(public readonly array $config) {}

    public static function fromConfig(?array $config = null): self
    {
        return new self($config ?? config('laneshift'));
    }

    /** @return string[] human-readable problems; empty = valid */
    public function validate(): array
    {
        $errors = [];
        $lanes = $this->config['lanes'] ?? [];
        foreach ($lanes as $name => $lane) {
            if (! in_array($name, self::LANES, true)) {
                $errors[] = "lanes.$name: unknown lane (expected rust|go)";
            }
            if (! is_string($lane['url'] ?? null) || ! preg_match('#^https?://[^/\s]+#', $lane['url'])) {
                $errors[] = "lanes.$name.url: must be an http(s) URL";
            }
        }
        foreach ($this->config['routes'] ?? [] as $i => $r) {
            if (! is_string($r['path'] ?? null) || ! str_starts_with($r['path'], '/')) {
                $errors[] = "routes.$i.path: must be a string starting with /";
            }
            if (! isset($lanes[$r['lane'] ?? ''])) {
                $errors[] = "routes.$i.lane: '".($r['lane'] ?? '')."' is not a configured lane";
            }
            foreach ($r['methods'] ?? [] as $m) {
                if (! is_string($m) || ! preg_match('/^[A-Za-z]+$/', $m)) {
                    $errors[] = "routes.$i.methods: invalid method";
                }
            }
        }
        foreach (array_merge($this->config['routes'] ?? [], isset($this->config['rate_limit']['default']) ? [['rate_limit' => $this->config['rate_limit']['default']]] : []) as $i => $r) {
            if (isset($r['rate_limit']) && (! is_int($r['rate_limit']['max'] ?? null) || ! is_int($r['rate_limit']['window'] ?? null))) {
                $errors[] = "routes.$i.rate_limit: needs integer max and window (seconds)";
            }
        }
        $sample = $this->config['shadow']['sample'] ?? 0;
        if (! is_numeric($sample) || $sample < 0 || $sample > 1) {
            $errors[] = 'shadow.sample: must be between 0 and 1';
        }

        return $errors;
    }

    public function assertValid(): self
    {
        if ($errors = $this->validate()) {
            throw new InvalidArgumentException("Invalid laneshift config:\n - ".implode("\n - ", $errors));
        }

        return $this;
    }

    public function routes(): array
    {
        return array_values($this->config['routes'] ?? []);
    }

    /** Matching route entry (first wins) or null for the PHP fallback. */
    public function match(string $path, string $method = 'GET'): ?array
    {
        foreach ($this->routes() as $r) {
            $methods = array_map('strtoupper', $r['methods'] ?? []);
            if ($methods && ! in_array(strtoupper($method), $methods, true)) {
                continue;
            }
            if (preg_match(self::regex($r['path']), $path)) {
                return $r;
            }
        }

        return null;
    }

    /** Lane name for a request; 'php' when nothing matches. */
    public function laneFor(string $path, string $method = 'GET'): string
    {
        return $this->match($path, $method)['lane'] ?? 'php';
    }

    /** Anchored PCRE (also valid RE2/nginx) for a glob. */
    public static function regex(string $glob, string $delim = '#'): string
    {
        return $delim.'^'.str_replace('\*', '.*', preg_quote($glob, $delim)).'$'.$delim;
    }

    public function lanes(): array
    {
        return $this->config['lanes'] ?? [];
    }

    public function phpUrl(): string
    {
        return $this->config['php']['url'] ?? 'http://127.0.0.1:8000';
    }

    /** The exact shape lanes and the proxy read (contract §1). */
    public function export(): array
    {
        $routes = array_map(fn ($r) => array_filter([
            'path' => $r['path'], 'lane' => $r['lane'],
            'methods' => isset($r['methods']) ? array_values(array_map('strtoupper', $r['methods'])) : null,
            'shadow' => ! empty($r['shadow']) ? true : null,
            'rate_limit' => $r['rate_limit'] ?? null,
        ], fn ($v) => $v !== null), $this->routes());

        $top = isset($this->config['rate_limit']) ? ['rate_limit' => $this->config['rate_limit']] : [];

        return $top + [
            'lanes' => (object) array_map(fn ($l) => ['url' => $l['url']], $this->lanes()),
            'routes' => $routes,
            'shadow' => [
                'sample' => (float) ($this->config['shadow']['sample'] ?? 0),
                'report' => (string) ($this->config['shadow']['report'] ?? ''),
            ],
            'php' => ['url' => $this->phpUrl()],
        ];
    }

    public function exportJson(): string
    {
        return json_encode($this->export(), JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES)."\n";
    }
}
