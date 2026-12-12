<?php

namespace Laneshift\Attributes;

use Attribute;

/** Field metadata: §26 rule string, where it travels (path|query|body), list item type, example value. */
#[Attribute(Attribute::TARGET_PROPERTY)]
final class Field
{
    public function __construct(
        public readonly ?string $rules = null,
        public readonly ?string $in = null,
        public readonly ?string $items = null,
        public readonly mixed $example = null,
    ) {}
}
