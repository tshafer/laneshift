<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Product extends Model
{
    protected $guarded = [];

    protected function casts(): array
    {
        return [
            'price' => 'decimal:2',
            'stock' => 'integer',
            'featured' => 'boolean',
            'tags' => 'array',
            'released_at' => 'datetime',
        ];
    }

    /** Shape shared with the Rust/Go lanes for /api/v2/products (shadow-diffed). */
    public function toApi(): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'slug' => $this->slug,
            'price' => (string) $this->price,
            'stock' => $this->stock,
            'featured' => $this->featured,
            'tags' => $this->tags,
            'released' => $this->released_at->format('Y-m-d'),
        ];
    }
}
