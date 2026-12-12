<?php
// Regenerates php_fixtures.json: what PHP computes for the §21 bucket and route key, so the Go
// proxy is tested against PHP itself.  php proxy/testdata/gen_fixtures.php > proxy/testdata/php_fixtures.json
$keys = ['', '127.0.0.1', '::1', '203.0.113.9', 'eyJpdiI6IkFCQyIsInZhbHVlIjoiWFlaIn0%3D', 'laneshift_demo_session', 'a', 'user-42',
         'Zm9vYmFy', 'ünïcödé', str_repeat('x', 300), '2001:db8::ff00:42:8329'];
for ($i = 0; $i < 40; $i++) { $keys[] = 'k'.$i.'-'.md5((string) $i); }
$buckets = [];
foreach ($keys as $k) { $buckets[] = ['key' => $k, 'bucket' => crc32($k) % 100]; }
$routes = [
  ['methods' => [], 'path' => '/canary/*'],
  ['methods' => ['GET'], 'path' => '/search*'],
  ['methods' => ['GET', 'POST'], 'path' => '/export/*'],
  ['methods' => ['post', 'get'], 'path' => '/api/v2/*'],
];
$rk = [];
foreach ($routes as $r) {
  $m = array_map('strtoupper', $r['methods']); sort($m);
  $rk[] = $r + ['key' => md5(implode(',', $m).'|'.$r['path'])];
}
echo json_encode(['buckets' => $buckets, 'route_keys' => $rk], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
