<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;

/** PHP side of the storage demo: it reads and writes the same `public` disk the Rust lane uploads to. */
class MediaController extends Controller
{
    public function storage()
    {
        return view('demo.rust-storage', ['files' => $this->files()]);
    }

    public function broadcast()
    {
        return view('demo.rust-broadcast');
    }

    public function list()
    {
        return response()->json(['lane' => 'php', 'disk' => 'public', 'files' => $this->files()]);
    }

    /** Laravel writes a text file; the Rust lane lists and reads it. */
    public function put(Request $request)
    {
        $path = 'uploads/php-'.now()->format('His').'.txt';
        Storage::disk('public')->put($path, 'written by PHP at '.now()->toDateTimeString());

        return response()->json(['lane' => 'php', 'stored_as' => $path, 'url' => Storage::disk('public')->url($path)]);
    }

    /** Serves a stored upload through Laravel (no storage:link needed). Locked to uploads/<plain name>. */
    public function file(string $path)
    {
        abort_unless(Storage::disk('public')->exists($path), 404);

        return Storage::disk('public')->response($path, null, [
            'X-Content-Type-Options' => 'nosniff',
            'Content-Security-Policy' => "default-src 'none'; sandbox",
            'X-Served-By' => 'php',
        ]);
    }

    private function files(): array
    {
        $disk = Storage::disk('public');

        return collect($disk->files('uploads'))->map(fn ($p) => [
            'path' => $p, 'bytes' => $disk->size($p), 'url' => $disk->url($p),
            'image' => (bool) preg_match('/\.(png|jpe?g|gif|webp)$/i', $p), 'php_view' => '/demo/rust-storage/file/'.$p,
        ])->values()->all();
    }
}
