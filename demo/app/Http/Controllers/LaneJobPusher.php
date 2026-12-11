<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\Redis;

/**
 * Pushes a job addressed to a Rust/Go lane worker onto the shared Laravel Redis queue.
 * Uses the payload format from ARCHITECTURE.md §7 (replaced by Laneshift's own pusher once that lands).
 */
class LaneJobPusher
{
    public function push(string $lane, string $origin, string $kind, array $payload): void
    {
        $uuid = (string) \Illuminate\Support\Str::uuid();
        $job = [
            'uuid' => $uuid,
            'displayName' => "LaneJob:$kind",
            'job' => 'Laneshift\\Bridge\\RunLaneJob',
            'maxTries' => 3,
            'data' => ['commandName' => 'Laneshift\\Bridge\\RunLaneJob', 'command' => '', 'lane' => $lane, 'origin' => $origin, 'kind' => $kind, 'payload' => $payload],
            'attempts' => 0,
            'id' => $uuid,
        ];
        $conn = Redis::connection();
        $conn->rpush('queues:'.$lane, json_encode($job));
    }
}
