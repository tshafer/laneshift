<?php

namespace Laneshift\Bridge;

use App\Models\LaneEvent;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Bus\Dispatchable;
use Illuminate\Queue\InteractsWithQueue;

/**
 * Demo copy of the bridge job (the Go/Rust libs serialize this exact class name, with
 * lane, handler and payload properties). Laravel runs it when lane === 'php'; Rust and Go
 * workers pick up the ones addressed to them from their own queue instead.
 */
class RunLaneJob implements ShouldQueue
{
    use Dispatchable, InteractsWithQueue, Queueable;

    /** `args` mirrors `payload`: the Go lib reads one name, the Rust crate the other. */
    public array $args;

    public function __construct(public string $lane, public string $handler, public array $payload = [])
    {
        $this->args = $payload;
    }

    public function handle(): void
    {
        if ($this->lane !== 'php') {
            // Not ours: put it back for the lane that owns it.
            $this->release(5);

            return;
        }
        LaneEvent::create([
            'origin' => (string) ($this->payload['origin'] ?? 'unknown'),
            'ran_in' => 'php',
            'kind' => (string) ($this->payload['kind'] ?? $this->handler),
            'payload' => $this->payload,
            'created_at' => now(),
        ]);
    }
}
