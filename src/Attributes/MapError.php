<?php

namespace Laneshift\Attributes;

use Attribute;

/** Error vocabulary of an operation: exception -> HTTP status + machine code + message template (`:field` placeholders). */
#[Attribute(Attribute::TARGET_CLASS | Attribute::IS_REPEATABLE)]
final class MapError
{
    public function __construct(
        public readonly string $exception,
        public readonly int $status,
        public readonly string $code,
        public readonly ?string $message = null,
    ) {}
}
