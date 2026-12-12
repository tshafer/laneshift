<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Facades\URL;

/** PHP side of /lane/<l>/{upload,uploads,uploads/delete,signed/*,s3/presign}: same contract as the rust and go lanes. */
class LaneStorageController extends Controller
{
    private const MAX_FILES = 40;

    private const IMAGES = ['image/png' => 'png', 'image/jpeg' => 'jpg', 'image/gif' => 'gif', 'image/webp' => 'webp'];

    private function out(array $d, int $code = 200): JsonResponse
    {
        return response()->json(['lane' => 'php'] + $d, $code, [], JSON_UNESCAPED_SLASHES);
    }

    private function gate(): ?JsonResponse
    {
        return Auth::check() ? null : $this->out(['error' => 'log in first (demo@example.com / password), then reload'], 401);
    }

    private function appUrl(): string
    {
        return rtrim(config('app.url'), '/');
    }

    /** A signed local URL served by this lane (relative signature, so it survives the proxy's Host). */
    private function signedUrl(string $path, int $seconds): string
    {
        return $this->appUrl().URL::temporarySignedRoute('lane.php.signed', $seconds, // seconds from now (Laravel's availableAt)
             ['path' => $path], false);
    }

    public function upload(Request $request): JsonResponse
    {
        if ($r = $this->gate()) {
            return $r;
        }
        $file = $request->file('file');
        if (! $file || ! $file->isValid()) {
            return $this->out(['error' => 'send an image in the multipart field `file`'], 422);
        }
        $bytes = file_get_contents($file->getRealPath());
        $ext = self::IMAGES[(new \finfo(FILEINFO_MIME_TYPE))->buffer($bytes)] ?? null; // by content, never by name
        if (! $ext) {
            return $this->out(['error' => 'the file is not a png, jpeg, gif or webp image (checked by content, not by name)'], 422);
        }
        $disk = Storage::disk('public');
        if (count($disk->files('uploads')) >= self::MAX_FILES) {
            return $this->out(['error' => 'demo storage is full ('.self::MAX_FILES.' files): delete some'], 409);
        }
        $path = 'uploads/'.bin2hex(random_bytes(8)).'.'.$ext;
        $disk->put($path, $bytes);

        return $this->out([
            'stored_as' => $path, 'original_name' => $file->getClientOriginalName(), 'bytes' => strlen($bytes),
            'disk' => 'public', 'url' => $disk->url($path), 'signed_url_60s' => $this->signedUrl($path, 60),
            'php_view' => '/demo/rust-storage/file/'.$path,
            'note' => 'name and extension were chosen from the content; the client\'s file name is only echoed back',
        ]);
    }

    public function uploads(Request $request): JsonResponse
    {
        $ttl = max(1, min(3600, (int) ($request->query('ttl') ?: 60)));
        $disk = Storage::disk('public');
        $files = collect($disk->files('uploads'))->map(fn ($p) => [
            'path' => $p, 'bytes' => $disk->size($p), 'image' => (bool) preg_match('/\.(png|jpg|gif|webp)$/', $p),
            'php_view' => '/demo/rust-storage/file/'.$p, 'signed_url' => $this->signedUrl($p, $ttl),
        ])->values()->all();

        return $this->out(['disk' => 'public', 'ttl' => $ttl, 'files' => $files]);
    }

    public function delete(Request $request): JsonResponse
    {
        if ($r = $this->gate()) {
            return $r;
        }
        $parts = explode('/', (string) $request->query('path'));
        // only direct children of uploads/, no dot segments: nothing outside the folder can be named
        if (count($parts) !== 2 || $parts[0] !== 'uploads' || in_array($parts[1], ['', '.', '..'], true) || str_contains($parts[1], "\0")) {
            return $this->out(['error' => 'only files directly in uploads/ can be deleted here'], 422);
        }
        Storage::disk('public')->delete(implode('/', $parts));

        return $this->out(['deleted' => implode('/', $parts)]);
    }

    /** 403 bad signature, 410 expired, 404 no such file. */
    public function signed(Request $request, string $path)
    {
        if (! URL::hasCorrectSignature($request, false)) {
            return $this->out(['error' => 'invalid signature', 'checked' => $request->getRequestUri()], 403);
        }
        if (! URL::signatureHasNotExpired($request)) {
            return $this->out(['error' => 'expired signature', 'checked' => $request->getRequestUri()], 410);
        }
        $parts = explode('/', $path);
        if (in_array('..', $parts, true) || ! Storage::disk('public')->exists($path)) {
            return $this->out(['error' => 'no such file'], 404);
        }

        return Storage::disk('public')->response($path, null, [
            'X-Content-Type-Options' => 'nosniff', 'Content-Security-Policy' => "default-src 'none'; sandbox",
        ]);
    }

    /** A presigned S3 GET (SigV4, hand-rolled) with the same throwaway credentials as the other lanes; nothing goes to AWS. */
    public function presign(Request $request): JsonResponse
    {
        if (! $request->has('path')) {
            return app(LaneParityController::class)->s3(); // parity's fixed-object sample (demo/lanes/PARITY.md)
        }
        $path = (string) $request->query('path');
        $parts = explode('/', $path);
        if ($path === '' || in_array('..', $parts, true) || in_array('', $parts, true)) {
            return $this->out(['error' => 'send ?path=<object key>'], 422);
        }
        [$key, $secret, $bucket, $region] = ['AKIAIOSFODNN7EXAMPLE', 'wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY', 'laneshift-demo', 'eu-west-1'];
        $host = "$bucket.s3.$region.amazonaws.com";
        $uri = '/'.implode('/', array_map('rawurlencode', $parts));
        $stamp = gmdate('Ymd\THis\Z');
        $date = substr($stamp, 0, 8);
        $scope = "$date/$region/s3/aws4_request";
        $q = [
            'X-Amz-Content-Sha256' => 'UNSIGNED-PAYLOAD', 'X-Amz-Algorithm' => 'AWS4-HMAC-SHA256',
            'X-Amz-Credential' => "$key/$scope", 'X-Amz-Date' => $stamp, 'X-Amz-SignedHeaders' => 'host', 'X-Amz-Expires' => '300',
        ];
        $enc = fn (array $a) => implode('&', array_map(fn ($k, $v) => rawurlencode($k).'='.rawurlencode($v), array_keys($a), $a));
        $sorted = $q;
        ksort($sorted, SORT_STRING);
        $canonical = "GET\n$uri\n".$enc($sorted)."\nhost:$host\n\nhost\nUNSIGNED-PAYLOAD";
        $sts = "AWS4-HMAC-SHA256\n$stamp\n$scope\n".hash('sha256', $canonical);
        $k = hash_hmac('sha256', 'aws4_request', hash_hmac('sha256', 's3', hash_hmac('sha256', $region, hash_hmac('sha256', $date, 'AWS4'.$secret, true), true), true), true);
        $sig = hash_hmac('sha256', $sts, $k);

        return $this->out([
            'url' => "https://$host$uri?".$enc($q).'&X-Amz-Signature='.$sig, 'query' => $q + ['X-Amz-Signature' => $sig],
            'public_url' => "https://$host$uri",
            'note' => 'throwaway example credentials; the signature is valid SigV4 for them, no request is made to AWS',
        ]);
    }
}
