<?php

namespace Laneshift\Tests\Fixtures;

use Illuminate\Database\Eloquent\Model;

class Post extends Model
{
    protected $guarded = [];

    protected $hidden = ['secret'];

    protected $casts = ['meta' => 'array', 'price' => 'decimal:2', 'published_at' => 'datetime', 'active' => 'boolean'];
}
