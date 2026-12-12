<?php

namespace App\Contracts\Billing;

use Illuminate\Database\Eloquent\ModelNotFoundException;

/** Read-only invoices seeded from contracts/seed.json; the Rust and Go lanes load the same file. Create does not persist (see CreateHandler). */
final class Store
{
    /** @var list<array>|null */
    private static ?array $rows = null;

    public static function all(): array
    {
        return self::$rows ??= json_decode(file_get_contents(base_path('contracts/seed.json')), true);
    }

    public static function find(int $id): array
    {
        foreach (self::all() as $r) {
            if ($r['id'] === $id) {
                return $r;
            }
        }
        throw (new ModelNotFoundException)->setModel('Invoice', [$id]);
    }

    public static function total(array $lines): int
    {
        return array_sum(array_map(fn ($l) => $l['qty'] * $l['unit_cents'], $lines));
    }
}
