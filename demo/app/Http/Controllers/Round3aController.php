<?php

namespace App\Http\Controllers;

use App\Models\Product;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Support\Facades\Cookie;
use Illuminate\Encryption\Encrypter;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\Facades\Validator;

/** PHP side of round-3 features 24-27 (signed URLs, Crypt + Hash, validation, resources), so pages can compare lanes with real Laravel. */
class Round3aController extends Controller
{
    private function json(array $body, int $status = 200): JsonResponse
    {
        return response()->json(['lane' => 'php'] + $body, $status);
    }

    // ---- 24 signed URLs -------------------------------------------------------------------

    public function signedLink(Request $r)
    {
        $ttl = max(1, min((int) $r->query('ttl', 60), 3600));
        $url = URL::temporarySignedRoute('r3a.download', now()->addSeconds($ttl), ['id' => 42, 'name' => (string) $r->query('name', 'report.txt')]);

        return $this->json(['url' => $url, 'expires_at' => now()->addSeconds($ttl)->timestamp, 'signed_by' => 'Illuminate\Routing\UrlGenerator::temporarySignedRoute']);
    }

    /** Behind the `signed` middleware: a bad or expired signature never reaches this method (403). */
    public function signedDownload(Request $r, int $id)
    {
        return $this->json(['file' => (string) $r->query('name'), 'id' => $id, 'content' => "Report #$id, served by php after hasValidSignature() passed.\n"]);
    }

    public function signedVerify(Request $r)
    {
        $req = Request::create((string) $r->input('url'));
        $correct = URL::hasCorrectSignature($req);
        $fresh = URL::signatureHasNotExpired($req);

        return $this->json(['valid' => $correct && $fresh, 'reason' => ! $correct ? 'invalid signature' : (! $fresh ? 'expired' : 'ok')]);
    }

    // ---- 25 Crypt and Hash ----------------------------------------------------------------

    /** Never APP_KEY itself: an open encrypt/decrypt endpoint on the real key would let anyone forge encrypted cookies. Same derivation as the Rust and Go demo lanes. */
    private function demoCrypt(): Encrypter
    {
        $key = (string) config('app.key');
        $raw = str_starts_with($key, 'base64:') ? base64_decode(substr($key, 7)) : $key;

        return new Encrypter(hash_hmac('sha256', 'laneshift-demo-crypt', $raw, true), config('app.cipher'));
    }

    public function cryptEncrypt(Request $r)
    {
        return $this->json(['payload' => $this->demoCrypt()->encryptString((string) $r->input('text'))]);
    }

    public function cryptDecrypt(Request $r)
    {
        try {
            return $this->json(['text' => $this->demoCrypt()->decryptString((string) $r->input('payload'))]);
        } catch (\Throwable $e) {
            return $this->json(['error' => class_basename($e).': '.$e->getMessage()], 422);
        }
    }

    /** `lane_note` is encrypted by Laravel's EncryptCookies middleware on the way out. */
    public function cookieSet(Request $r)
    {
        return $this->json(['set' => (string) $r->input('value')])->withCookie(Cookie::make('lane_note', (string) $r->input('value'), 10));
    }

    /** ... and decrypted by it on the way in: `$request->cookie()` is already plain text (null if the MAC or name prefix fails). */
    public function cookieGet(Request $r)
    {
        return $this->json(['value' => $r->cookie('lane_note'), 'raw' => $r->cookies->get('lane_note') !== null]);
    }

    public function hashMake(Request $r)
    {
        $t = hrtime(true);
        $hash = Hash::make((string) $r->input('plain'));

        return $this->json(['hash' => $hash, 'ms' => (hrtime(true) - $t) / 1e6]);
    }

    public function hashCheck(Request $r)
    {
        $hashed = (string) $r->input('hashed');
        // the browser supplies this hash: refuse work factors a stored hash would never have (it would pin a CPU)
        $info = password_get_info($hashed);
        $opts = $info['options'] ?? [];
        if (($opts['cost'] ?? 0) > 14 || ($opts['memory_cost'] ?? 0) > 65536 || ($opts['time_cost'] ?? 0) > 6 || ($opts['threads'] ?? 0) > 4) {
            return $this->json(['error' => 'hash work factor too high for the demo (bcrypt cost <= 14, argon2 m <= 64 MiB)'], 422);
        }
        try {
            $ok = Hash::check((string) $r->input('plain'), $hashed);
        } catch (\Throwable) {
            $ok = false;
        }

        return $this->json(['check' => $ok, 'needs_rehash' => password_needs_rehash($hashed, PASSWORD_BCRYPT, ['cost' => (int) env('BCRYPT_ROUNDS', 12)])]);
    }

    // ---- 26 validation --------------------------------------------------------------------

    public const RULES = [
        'name' => 'required|string|min:3|max:40',
        'email' => 'required|email|unique:users,email',
        'age' => 'required|integer|between:18,120',
        'password' => 'required|string|min:8|confirmed',
        'role' => 'required|in:buyer,seller',
        'tos' => 'accepted',
        'tags' => 'array|max:4',
        'tags.*' => 'alpha_dash|max:10',
    ];

    /** Renders Laravel's own 422 body (`{"message", "errors"}`) because the request asks for JSON. */
    public function validateForm(Request $r)
    {
        $data = Validator::make($r->json()->all(), self::RULES)->validate();

        return $this->json(['valid' => true, 'validated' => $data]);
    }

    // ---- 27 resources and pagination -------------------------------------------------------

    public function productsPage(Request $r)
    {
        $per = max(1, min((int) $r->query('per_page', 5), 50));
        $q = Product::query()->orderBy('id');
        $p = match ($r->query('kind', 'length')) {
            'simple' => $q->simplePaginate($per)->withQueryString(),
            'cursor' => $q->cursorPaginate($per)->withQueryString(),
            default => $q->paginate($per)->withQueryString(),
        };
        $p->setCollection($p->getCollection()->map->toApi());

        return JsonResource::collection($p);
    }
}
