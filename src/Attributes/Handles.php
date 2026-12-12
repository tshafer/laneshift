<?php

namespace Laneshift\Attributes;

use Attribute;

/** The invokable class that serves this contract in PHP: __invoke(Request): Response (§31B). */
#[Attribute(Attribute::TARGET_CLASS)]
final class Handles
{
    public function __construct(public readonly string $id) {}
}
