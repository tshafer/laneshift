<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('orders', function (Blueprint $table) {
            $table->id();
            // written by PHP when the order is placed
            $table->string('lane');
            $table->text('items');
            $table->integer('total_cents');
            $table->string('request_id')->nullable();
            $table->text('steps')->nullable();
            $table->double('pushed_at_ms')->nullable();
            // written only by the queue worker (php, rust or go), which may finish before PHP is done
            $table->double('picked_at_ms')->nullable();
            $table->double('finished_at_ms')->nullable();
            $table->string('worker')->nullable();
            $table->text('result')->nullable();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('orders');
    }
};
