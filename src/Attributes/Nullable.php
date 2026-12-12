<?php

namespace Laneshift\Attributes;

use Attribute;

/** Marks a property that may be null/absent when its PHP type cannot say so (same as `?T`). */
#[Attribute(Attribute::TARGET_PROPERTY)]
final class Nullable {}
