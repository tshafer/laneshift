<?php

namespace Laneshift\Attributes;

use Attribute;

/** One HTTP+JSON operation, declared once (§31B). Goes on the request DTO (or any class when `request` is given). */
#[Attribute(Attribute::TARGET_CLASS)]
final class Contract
{
    public function __construct(
        public readonly string $id,
        public readonly string $method,
        public readonly string $path,
        public readonly string $response,
        public readonly ?string $request = null,
        public readonly ?string $name = null,
        public readonly int $status = 200,
        public readonly string $sideEffects = 'none', // none | idempotent | writes
        public readonly bool $shadowSafe = false,
        public readonly ?int $timeoutMs = null,
        public readonly ?string $lane = null,
        public readonly bool $shadow = false,
        public readonly ?array $canary = null,
        public readonly ?array $cache = null,
        public readonly ?array $rateLimit = null,
    ) {}
}
