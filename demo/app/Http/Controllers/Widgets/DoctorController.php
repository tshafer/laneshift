<?php

namespace App\Http\Controllers\Widgets;

use App\Http\Controllers\Controller;
use Illuminate\Support\Facades\Process;

/** Docs widget DoctorLab: runs the real `php artisan laneshift:doctor` and returns its checks as JSON. */
class DoctorController extends Controller
{
    public function __invoke()
    {
        $t = hrtime(true);
        $r = Process::path(base_path())->timeout(30)->run([PHP_BINARY, 'artisan', 'laneshift:doctor', '--no-ansi']);
        $out = trim($r->output()."\n".$r->errorOutput());
        $checks = [];
        foreach (preg_split('/\R/', $out) as $line) {
            if (preg_match('/^(✔|✘)\s+(.*?)(?:\s+—\s+(.*))?$/u', $line, $m)) {
                $checks[] = ['ok' => $m[1] === '✔', 'label' => $m[2], 'hint' => $m[3] ?? ''];
            }
        }

        return response()->json([
            'lane' => 'php', 'command' => 'php artisan laneshift:doctor', 'exit' => $r->exitCode(),
            'checks' => $checks, 'output' => $out, 'ms' => round((hrtime(true) - $t) / 1e6),
        ]);
    }
}
