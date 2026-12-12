<?php

namespace App\Http\Controllers;

use App\Models\Product;
use Symfony\Component\HttpFoundation\StreamedResponse;

/** /lane/php/export/products.{csv,json}: same columns and rows as the Go and Rust lanes. */
class LaneExportController extends Controller
{
    public function csv(): StreamedResponse
    {
        return response()->stream(function () {
            // not fputcsv: it quotes any field with a space; Go and Rust quote only on , " or a newline, and the three files must match
            $line = fn (array $r) => implode(',', array_map(fn ($v) => strpbrk((string) $v, ",\"\n\r") !== false ? '"'.str_replace('"', '""', (string) $v).'"' : (string) $v, $r))."\n";
            echo $line(['id', 'name', 'slug', 'price', 'stock', 'featured', 'tags', 'released']);
            foreach (Product::query()->orderBy('id')->cursor() as $p) {
                $a = $p->toApi();
                echo $line([$a['id'], $a['name'], $a['slug'], $a['price'], $a['stock'], $a['featured'] ? 'true' : 'false', implode('|', $a['tags'] ?? []), $a['released']]);
            }
        }, 200, ['Content-Type' => 'text/csv; charset=utf-8', 'Content-Disposition' => 'attachment; filename="products.csv"']);
    }

    public function json()
    {
        $rows = Product::query()->orderBy('id')->get()->map->toApi()->all();

        return response()->json(['lane' => 'php', 'count' => count($rows), 'products' => $rows]);
    }
}
