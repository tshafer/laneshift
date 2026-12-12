<?php

namespace Database\Seeders;

use App\Models\Product;
use App\Models\User;
use Illuminate\Database\Seeder;
use Illuminate\Support\Str;

class DatabaseSeeder extends Seeder
{
    public function run(): void
    {
        User::updateOrCreate(['email' => 'demo@example.com'], [
            'name' => 'Demo Shopper',
            'password' => bcrypt('password'),
        ]);

        $adjectives = ['Brass', 'Walnut', 'Linen', 'Ceramic', 'Copper', 'Slate', 'Maple', 'Indigo', 'Matte', 'Woven'];
        $nouns = ['Lamp', 'Kettle', 'Notebook', 'Backpack', 'Mug', 'Planter', 'Clock', 'Tray', 'Stool', 'Blanket', 'Speaker', 'Bottle'];
        $tags = ['home', 'kitchen', 'office', 'travel', 'gift', 'outdoor', 'sale', 'new'];

        mt_srand(42);
        $n = 0;
        foreach ($adjectives as $a) {
            foreach ($nouns as $noun) {
                if (++$n > 60) {
                    break 2;
                }
                $name = "$a $noun";
                Product::updateOrCreate(['slug' => Str::slug($name)], [
                    'name' => $name,
                    'description' => "A $a ".strtolower($noun).' for people who like things that last. Hand-checked, ships in two days.',
                    'price' => number_format(mt_rand(500, 15000) / 100, 2, '.', ''),
                    'stock' => mt_rand(0, 40),
                    'featured' => mt_rand(1, 6) === 1,
                    'tags' => array_values(array_unique([$tags[mt_rand(0, 7)], $tags[mt_rand(0, 7)]])),
                    'released_at' => now()->subDays(mt_rand(1, 700))->startOfDay(),
                ]);
            }
        }
    }
}
