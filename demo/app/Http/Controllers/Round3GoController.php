<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Encryption\Encrypter;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\Facades\Validator;

/**
 * Laravel's side of the round 3 demos for signed URLs, Crypt, Hash and validation. The Go lane
 * serves the same operations under /lane/go/..., so each page can hand a value from one to the other.
 */
class Round3GoController extends Controller
{
    /** The rules the validation page posts against; the Go lane uses the same list. */
    public const RULES = [
        'name' => 'required|string|min:2|max:40',
        'email' => 'required|email',
        'slug' => 'required|alpha_dash|max:40|unique:products,slug',
        'age' => 'required|integer|between:18,120',
        'website' => 'nullable|url',
        'password' => 'required|string|min:8|confirmed',
        'tags.*' => 'string|alpha_dash|max:12',
    ];

    /**
     * The demo endpoints never use APP_KEY directly: an open encrypt/decrypt endpoint keyed with it
     * would let anyone read or forge Laravel's encrypted cookies. The Go lane derives the same key.
     */
    private function demoCrypt(): Encrypter
    {
        $key = (string) config('app.key');
        $raw = str_starts_with($key, 'base64:') ? base64_decode(substr($key, 7)) : $key;

        return new Encrypter(hash_hmac('sha256', 'laneshift-demo-crypt', $raw, true), config('app.cipher'));
    }

    public function signedMake(Request $r)
    {
        $id = $r->query('id', '7');
        $ttl = (int) $r->query('ttl', 0);
        URL::forceRootUrl($r->getSchemeAndHttpHost());
        if ($r->query('target') === 'go') {
            // The Go lane has no Laravel route to sign: build the URL and sign it the way UrlGenerator does.
            $expires = $ttl > 0 ? now()->addSeconds($ttl)->getTimestamp() : null;
            $base = $r->getSchemeAndHttpHost().'/lane/go/signed/dl/'.rawurlencode($id).($expires ? '?expires='.$expires : '');
            $url = $base.($expires ? '&' : '?').'signature='.hash_hmac('sha256', $base, (string) config('app.key'));
            $out = ['lane' => 'php', 'target' => 'go', 'url' => $url, 'temporary' => $ttl > 0];
            if ($expires) {
                $out['expires'] = $expires;
            }

            return response()->json($out)->header('X-Served-By', 'php');
        }
        $url = $ttl > 0
            ? URL::temporarySignedRoute('r3.signed.dl', now()->addSeconds($ttl), ['id' => $id])
            : URL::signedRoute('r3.signed.dl', ['id' => $id]);
        $out = ['lane' => 'php', 'target' => 'php', 'url' => $url, 'temporary' => $ttl > 0];
        if ($ttl > 0) {
            $out['expires'] = now()->addSeconds($ttl)->getTimestamp();
        }

        return response()->json($out)->header('X-Served-By', 'php');
    }

    public function signedDownload(string $id)
    {
        return response()->json(['lane' => 'php', 'ok' => true, 'id' => $id, 'message' => 'signature valid'])->header('X-Served-By', 'php');
    }

    public function crypt(Request $r)
    {
        return response()->json(['lane' => 'php', 'cipher' => config('app.cipher'), 'payload' => $this->demoCrypt()->encryptString((string) $r->input('value', ''))])->header('X-Served-By', 'php');
    }

    public function decrypt(Request $r)
    {
        try {
            $v = $this->demoCrypt()->decryptString((string) $r->input('payload', ''));
        } catch (\Throwable) {
            return response()->json(['lane' => 'php', 'error' => 'The payload is invalid.'], 422)->header('X-Served-By', 'php');
        }

        return response()->json(['lane' => 'php', 'value' => $v])->header('X-Served-By', 'php');
    }

    public function hash(Request $r)
    {
        $h = Hash::make((string) $r->input('plain', ''));

        return response()->json(['lane' => 'php', 'hash' => $h, 'needs_rehash' => Hash::needsRehash($h)])->header('X-Served-By', 'php');
    }

    public function hashCheck(Request $r)
    {
        $hash = (string) $r->input('hash', '');
        // Hash::check would spend 2^cost rounds for whatever cost the caller wrote into the hash.
        if (! preg_match('/^\$2[aby]\$(\d{2})\$[.\/A-Za-z0-9]{53}$/', $hash, $m) || (int) $m[1] > 12) {
            return response()->json(['lane' => 'php', 'error' => 'Only bcrypt hashes up to cost 12 are accepted by the demo.'], 422)->header('X-Served-By', 'php');
        }
        try {
            $match = Hash::check((string) $r->input('plain', ''), $hash);
            $rehash = Hash::needsRehash($hash);
        } catch (\Throwable) {
            $match = $rehash = false;
        }

        return response()->json(['lane' => 'php', 'match' => $match, 'needs_rehash' => $rehash])->header('X-Served-By', 'php');
    }

    public function validate(Request $r)
    {
        $v = Validator::make($r->json()->all(), self::RULES);
        if ($v->fails()) {
            $msg = $v->errors()->first();
            $n = count($v->errors()->all()) - 1;
            $msg .= $n === 1 ? ' (and 1 more error)' : ($n > 1 ? " (and $n more errors)" : '');

            return response()->json(['message' => $msg, 'errors' => $v->errors()], 422)->header('X-Served-By', 'php');
        }
        $out = $v->validated();
        unset($out['password']);

        return response()->json(['lane' => 'php', 'validated' => $out])->header('X-Served-By', 'php');
    }
}
