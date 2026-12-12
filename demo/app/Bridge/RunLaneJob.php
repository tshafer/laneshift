<?php

namespace Laneshift\Bridge;

use App\Models\LaneEvent;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Bus\Dispatchable;
use Illuminate\Queue\InteractsWithQueue;
use Illuminate\Support\Facades\DB;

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
        if ($this->handler === 'fulfil_order') {
            $this->fulfilOrder((int) $this->payload['order_id']);
        }
        LaneEvent::create([
            'origin' => (string) ($this->payload['origin'] ?? 'unknown'),
            'ran_in' => 'php',
            'kind' => (string) ($this->payload['kind'] ?? $this->handler),
            'payload' => $this->payload,
            'created_at' => now(),
        ]);
    }

    /** Same work as the Rust and Go handlers: add the order's lines up again and mark it fulfilled. */
    private function fulfilOrder(int $id): void
    {
        $orders = DB::table('orders')->where('id', $id);
        $orders->update(['picked_at_ms' => microtime(true) * 1000, 'worker' => 'php pid '.getmypid()]);
        $o = DB::table('orders')->find($id);
        $lines = json_decode($o->items, true);
        $sum = array_sum(array_map(fn ($l) => $l['qty'] * $l['cents'], $lines));
        $orders->update(['finished_at_ms' => microtime(true) * 1000, 'result' => json_encode(
            ['order_id' => $id, 'lines_added_up' => count($lines), 'total_matches' => $sum === (int) $o->total_cents, 'status' => 'fulfilled'])]);
    }
}
