<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

/**
 * The PHP lane of the unified Sanctum page. The demo app does not install laravel/sanctum, so this is a hand-written twin
 * of what HasApiTokens::createToken() and PersonalAccessToken::findToken() do (`<id>|<40 chars><crc32b>`, stored as sha256,
 * abilities as JSON) over the same personal_access_tokens table the Rust and Go lanes read and write.
 */
class LaneSanctumController extends Controller
{
    private function ensureTable(): void
    {
        if (! Schema::hasTable('personal_access_tokens')) {
            DB::statement('CREATE TABLE personal_access_tokens (id INTEGER PRIMARY KEY AUTOINCREMENT, tokenable_type VARCHAR NOT NULL, tokenable_id INTEGER NOT NULL, name TEXT NOT NULL, token VARCHAR(64) NOT NULL UNIQUE, abilities TEXT, last_used_at DATETIME, expires_at DATETIME, created_at DATETIME, updated_at DATETIME)');
        }
    }

    public function mint(Request $r)
    {
        $user = $r->user();
        if (! $user) {
            return response()->json(['lane' => 'php', 'error' => 'log in first (demo@example.com / password), then reload'], 401);
        }
        $this->ensureTable();
        $abilities = array_values(array_filter((array) $r->input('abilities', []), 'is_string')) ?: ['read'];
        $entropy = \Illuminate\Support\Str::random(40);
        $plain = $entropy.hash('crc32b', $entropy);
        $now = now()->utc()->format('Y-m-d H:i:s');
        $id = DB::table('personal_access_tokens')->insertGetId([
            'tokenable_type' => 'App\\Models\\User', 'tokenable_id' => $user->id, 'name' => (string) ($r->input('name') ?: 'php-lane-demo'),
            'token' => hash('sha256', $plain), 'abilities' => json_encode($abilities), 'created_at' => $now, 'updated_at' => $now,
        ]);

        return response()->json(['lane' => 'php', 'token' => "$id|$plain", 'name' => 'php-lane-demo', 'abilities' => $abilities,
            'note' => 'shown once; stored as sha256 in personal_access_tokens, same as Sanctum']);
    }

    /** 401 without a valid token (or session), 403 when the token lacks `?ability=`, 200 otherwise: same contract in every lane. */
    public function protected(Request $r)
    {
        $need = (string) $r->query('ability', 'read');
        $who = null;
        if ($bearer = $r->bearerToken()) {
            $this->ensureTable();
            [$id, $plain] = array_pad(explode('|', $bearer, 2), 2, null);
            $row = ctype_digit((string) $id) && $plain ? DB::table('personal_access_tokens')->find((int) $id) : null;
            if ($row && hash_equals($row->token, hash('sha256', $plain)) && (! $row->expires_at || $row->expires_at > now()->utc()->format('Y-m-d H:i:s'))) {
                DB::table('personal_access_tokens')->where('id', $row->id)->update(['last_used_at' => now()->utc()->format('Y-m-d H:i:s')]);
                $who = ['auth' => 'token', 'user_id' => $row->tokenable_id, 'token' => $row->name, 'token_id' => $row->id, 'abilities' => json_decode($row->abilities, true) ?: []];
            }
        } elseif ($r->user()) {
            $who = ['auth' => 'session', 'user_id' => $r->user()->id, 'abilities' => ['*']];
        }
        if (! $who) {
            return response()->json(['lane' => 'php', 'error' => 'Unauthenticated.', 'need' => $need], 401);
        }
        if (! in_array('*', $who['abilities'], true) && ! in_array($need, $who['abilities'], true)) {
            return response()->json(['lane' => 'php', 'error' => 'token lacks ability', 'need' => $need, 'who' => $who], 403);
        }

        return response()->json(['lane' => 'php', 'ok' => true, 'need' => $need, 'who' => $who]);
    }
}
