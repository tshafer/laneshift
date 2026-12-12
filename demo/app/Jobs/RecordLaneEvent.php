<?php

namespace App\Jobs;

use App\Models\LaneEvent;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Bus\Dispatchable;
use Illuminate\Queue\InteractsWithQueue;

/** A job that Laravel's own queue worker runs, whoever pushed it (php, rust or go). */
class RecordLaneEvent implements ShouldQueue
{
    use Dispatchable, InteractsWithQueue, Queueable;

    public function __construct(public string $origin, public string $kind, public array $payload = []) {}

    public function handle(): void
    {
        LaneEvent::create([
            'origin' => $this->origin,
            'ran_in' => 'php',
            'kind' => $this->kind,
            'payload' => $this->payload,
            'created_at' => now(),
        ]);
    }
}
