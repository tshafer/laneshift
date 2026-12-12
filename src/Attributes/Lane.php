<?php

namespace Laneshift\Attributes;

use Attribute;

/** Serve this controller (class, method or invokable) from a lane. Same options as a config/laneshift.php route (§31A). */
#[Attribute(Attribute::TARGET_CLASS | Attribute::TARGET_METHOD | Attribute::IS_REPEATABLE)]
final class Lane
{
    public function __construct(
        public readonly string $lane,
        public readonly bool $shadow = false,
        public readonly ?array $canary = null,
        public readonly ?array $cache = null,
        public readonly ?array $rateLimit = null,
        public readonly ?array $methods = null,
    ) {}

    /** The §1 route-map options (no path). */
    public function options(): array
    {
        return array_filter([
            'lane' => $this->lane,
            'methods' => $this->methods ? array_values(array_map('strtoupper', $this->methods)) : null,
            'shadow' => $this->shadow ?: null,
            'rate_limit' => $this->rateLimit,
            'canary' => $this->canary,
            'cache' => $this->cache,
        ], fn ($v) => $v !== null);
    }
}
