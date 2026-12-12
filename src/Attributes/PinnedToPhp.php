<?php

namespace Laneshift\Attributes;

use Attribute;

/** Keep this controller on PHP even when a broader rule would move it (§31A; becomes a §30 pin when pins exist). */
#[Attribute(Attribute::TARGET_CLASS | Attribute::TARGET_METHOD | Attribute::IS_REPEATABLE)]
final class PinnedToPhp
{
    public function __construct(public readonly string $reason = '') {}
}
