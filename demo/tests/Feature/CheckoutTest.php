<?php

namespace Tests\Feature;

use App\Models\Product;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Queue;
use Laneshift\Bridge\RunLaneJob;
use Tests\TestCase;

class CheckoutTest extends TestCase
{
    use RefreshDatabase;

    public function test_order_stays_in_the_lane_and_its_job_goes_to_that_lanes_queue(): void
    {
        Queue::fake();
        $p = Product::create(['name' => 'Mug', 'slug' => 'mug', 'description' => 'A mug', 'price' => '12.50', 'stock' => 3, 'tags' => [], 'released_at' => now()]);

        $this->withSession(['cart' => [$p->id => 2]])->withHeader('Referer', 'http://localhost/lane/go/checkout')
            ->post('/checkout')->assertRedirect('/lane/go/order/1')->assertSessionMissing('cart');

        Queue::assertPushedOn('go', RunLaneJob::class);
        $this->assertDatabaseHas('orders', ['id' => 1, 'lane' => 'go', 'total_cents' => 2500]);
        $this->getJson('/lane/php/orders/1/timeline')->assertOk()->assertJsonPath('done', false);
        $this->flushSession()->getJson('/lane/php/orders/1/timeline')->assertNotFound();
    }
}
