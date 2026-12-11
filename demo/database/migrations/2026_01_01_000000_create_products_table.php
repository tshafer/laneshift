<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('products', function (Blueprint $table) {
            $table->id();
            $table->string('name');
            $table->string('slug')->unique();
            $table->text('description');
            $table->decimal('price', 8, 2);
            $table->unsignedInteger('stock')->default(0);
            $table->boolean('featured')->default(false);
            $table->json('tags');
            $table->dateTime('released_at');
            $table->timestamps();
        });

        Schema::create('lane_events', function (Blueprint $table) {
            $table->id();
            $table->string('origin');   // who pushed the job: php|rust|go
            $table->string('ran_in');   // who executed it: php|rust|go
            $table->string('kind');
            $table->json('payload');
            $table->dateTime('created_at');
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('lane_events');
        Schema::dropIfExists('products');
    }
};
