<?php

namespace Laneshift\Attributes;

use Attribute;

#[Attribute(Attribute::TARGET_CLASS | Attribute::TARGET_PROPERTY | Attribute::TARGET_CLASS_CONSTANT)]
final class Doc
{
    public function __construct(public readonly string $text) {}
}
