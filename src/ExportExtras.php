<?php

namespace Laneshift;

/** Config sections the lanes read besides the route map: disks, broadcast, console (ARCHITECTURE §23, §28). */
class ExportExtras
{
    private const DISK_KEYS = ['driver', 'root', 'url', 'visibility', 'bucket', 'region', 'key', 'secret', 'endpoint', 'use_path_style_endpoint'];

    /** @return array<string, array> local and s3 disks from config/filesystems.php; contains secrets */
    public static function disks(?array $disks = null): array
    {
        $out = [];
        foreach ($disks ?? config('filesystems.disks', []) as $name => $d) {
            if (! in_array($d['driver'] ?? null, ['local', 's3'], true)) {
                continue;
            }
            $out[$name] = array_filter(array_intersect_key($d, array_flip(self::DISK_KEYS)), fn ($v) => $v !== null && $v !== '');
        }

        return $out;
    }

    /** @return array|null the reverb/pusher connection (the default one when it is one of them), else null */
    public static function broadcast(?array $cfg = null): ?array
    {
        $cfg ??= config('broadcasting', []);
        $conns = $cfg['connections'] ?? [];
        $default = $cfg['default'] ?? null;
        $name = in_array($default, ['reverb', 'pusher'], true) ? $default : collect(['reverb', 'pusher'])->first(fn ($n) => ! empty($conns[$n]['key']));
        if (! $name || empty($conns[$name])) {
            return null;
        }
        $c = $conns[$name];
        $o = $c['options'] ?? [];
        $host = $o['host'] ?? (isset($o['cluster']) ? "api-{$o['cluster']}.pusher.com" : null);
        $scheme = $o['scheme'] ?? (($o['useTLS'] ?? true) ? 'https' : 'http');

        return array_filter([
            'driver' => $name, 'app_id' => isset($c['app_id']) ? (string) $c['app_id'] : null, 'key' => $c['key'] ?? null, 'secret' => $c['secret'] ?? null,
            'host' => $host, 'port' => isset($o['port']) ? (int) $o['port'] : ($scheme === 'https' ? 443 : 80), 'scheme' => $scheme,
        ], fn ($v) => $v !== null && $v !== '');
    }

    /** @return array{token:string}|null */
    public static function console(?array $cfg = null): ?array
    {
        $t = ($cfg ?? config('laneshift.console', []))['token'] ?? null;

        return $t ? ['token' => (string) $t] : null;
    }

    /** The exact file laneshift:export-config writes (route map + extras); doctor compares against it. */
    public static function json(RouteMap $map): string
    {
        return json_encode($map->export() + self::all(), JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES)."\n";
    }

    public static function all(): array
    {
        return array_filter(['disks' => self::disks() ?: null, 'broadcast' => self::broadcast(), 'console' => self::console(), 'pins' => Livewire::pins() ?: null]);
    }
}
