<?php
// Generates aws.json and pusher.json from the REAL aws/aws-sdk-php and pusher/pusher-php-server
// (the libraries Laravel's S3 disk and PusherBroadcaster call). Usage:
//   composer require pusher/pusher-php-server aws/aws-sdk-php   (in any scratch dir)
//   php gen_aws_pusher.php /path/to/scratch/vendor/autoload.php
require $argv[1];

use Aws\Credentials\Credentials;
use Aws\Signature\S3SignatureV4;
use Aws\S3\S3Client;
use GuzzleHttp\Client;
use GuzzleHttp\Handler\MockHandler;
use GuzzleHttp\HandlerStack;
use GuzzleHttp\Middleware;
use GuzzleHttp\Psr7\Response;
use GuzzleHttp\Psr7\Request;
use Pusher\Pusher;

$out = __DIR__;
$start = 1700000000; // 2023-11-14T22:13:20Z
$creds = ['key' => 'AKIAIOSFODNN7EXAMPLE', 'secret' => 'wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY'];

// ---- S3 presign exactly as Laravel's AwsS3V3Adapter::getTemporaryUrl does ----
$cases = [
  ['name' => 'aws-vhost', 'region' => 'us-east-1', 'endpoint' => null, 'pathStyle' => false, 'bucket' => 'my-bucket', 'key' => 'reports/2024/q1.pdf', 'ttl' => 600],
  ['name' => 'aws-vhost-eu-encoded', 'region' => 'eu-west-1', 'endpoint' => null, 'pathStyle' => false, 'bucket' => 'my-bucket', 'key' => "dir with space/ü & é+plus/(x)'!*.txt", 'ttl' => 3600],
  ['name' => 'minio-pathstyle', 'region' => 'us-east-1', 'endpoint' => 'http://127.0.0.1:9000', 'pathStyle' => true, 'bucket' => 'laneshift', 'key' => 'a/b c.txt', 'ttl' => 300],
  ['name' => 'custom-vhost', 'region' => 'auto', 'endpoint' => 'https://abc.r2.cloudflarestorage.com', 'pathStyle' => false, 'bucket' => 'media', 'key' => 'x.png', 'ttl' => 60],
];
$presign = [];
foreach ($cases as $c) {
    $cfg = ['version' => 'latest', 'region' => $c['region'], 'credentials' => $creds, 'use_path_style_endpoint' => $c['pathStyle']];
    if ($c['endpoint']) $cfg['endpoint'] = $c['endpoint'];
    $client = new S3Client($cfg);
    $cmd = $client->getCommand('GetObject', ['Bucket' => $c['bucket'], 'Key' => $c['key']]);
    $req = $client->createPresignedRequest($cmd, "+{$c['ttl']} seconds", ['start_time' => $start]);
    // createPresignedRequest takes the clock from the option only for the signature; expires is relative to start_time
    $presign[] = $c + ['start' => $start, 'url' => (string) $req->getUri()];
}

// ---- Header-signed request (what the SDK sends for PutObject etc.) ----
$sig = new S3SignatureV4('s3', 'us-east-1');
$credObj = new Credentials($creds['key'], $creds['secret']);
$signed = [];
foreach ([
  ['PUT', 'http://127.0.0.1:9000/laneshift/dir/a%20b.txt', ['Content-Type' => 'text/plain'], 'hello world'],
  ['GET', 'http://127.0.0.1:9000/laneshift?list-type=2&prefix=dir%2F&delimiter=%2F', [], ''],
  ['DELETE', 'https://my-bucket.s3.us-east-1.amazonaws.com/k.txt', [], ''],
  ['POST', 'http://127.0.0.1:9000/laneshift/big.bin?uploads', [], ''],
] as [$m, $url, $h, $body]) {
    $r = new Request($m, $url, $h + ['x-amz-content-sha256' => hash('sha256', $body)], $body);
    $r = $sig->signRequest($r, $credObj);
    $hd = [];
    foreach ($r->getHeaders() as $k => $v) $hd[strtolower($k)] = $v[0];
    $signed[] = ['method' => $m, 'url' => $url, 'body' => $body, 'headers' => $hd];
}
file_put_contents("$out/aws.json", json_encode(['credentials' => $creds, 'presign' => $presign, 'signed' => $signed], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE));

// ---- Pusher: trigger request (captured through a mock Guzzle handler) and channel auth ----
$history = [];
$mock = new MockHandler(array_fill(0, 10, new Response(200, [], '{}')));
$stack = HandlerStack::create($mock);
$stack->push(Middleware::history($history));
$pusher = new Pusher('app-key', 'app-secret', '42', ['host' => '127.0.0.1', 'port' => 8080, 'scheme' => 'http', 'useTLS' => false], new Client(['handler' => $stack]));

$events = [
  ['channels' => ['orders'], 'name' => 'OrderShipped', 'data' => ['id' => 7, 'url' => 'http://x/y', 'note' => 'café <b>&</b>'], 'socket' => null],
  ['channels' => ['private-user.1', 'presence-room.2'], 'name' => 'App\\Events\\Ping', 'data' => ['a' => [1, 2, 3], 'ok' => true, 'n' => null], 'socket' => '1234.5678'],
];
$evout = [];
foreach ($events as $e) {
    $pusher->trigger($e['channels'], $e['name'], $e['data'], $e['socket'] ? ['socket_id' => $e['socket']] : []);
    $rq = end($history)['request'];
    parse_str($rq->getUri()->getQuery(), $q);
    $evout[] = $e + ['request' => [
        'path' => $rq->getUri()->getPath(), 'query' => $q, 'rawQuery' => $rq->getUri()->getQuery(),
        'body' => (string) $rq->getBody(), 'contentType' => $rq->getHeaderLine('Content-Type'),
    ]];
}
$auth = [];
foreach ([
  ['private-orders.1', '1234.5678', null],
  ['presence-room.1', '1234.5678', ['id' => '9', 'info' => ['name' => 'Ada/Lovelace', 'n' => 'é']]],
  ['presence-room.1', '1234.5678', ['id' => '9', 'info' => []]],
  ['presence-room.1', '1234.5678', ['id' => '10', 'info' => null]],
] as [$ch, $sid, $user]) {
    $json = $user === null ? $pusher->authorizeChannel($ch, $sid)
        : $pusher->authorizePresenceChannel($ch, $sid, $user['id'], $user['info']);
    $auth[] = ['channel' => $ch, 'socket_id' => $sid, 'user' => $user, 'response' => $json];
}
file_put_contents("$out/pusher.json", json_encode(['app_id' => '42', 'key' => 'app-key', 'secret' => 'app-secret', 'events' => $evout, 'auth' => $auth], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE));
echo "ok\n";
