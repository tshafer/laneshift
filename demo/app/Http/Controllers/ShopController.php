<?php

namespace App\Http\Controllers;

use App\Jobs\RecordLaneEvent;
use App\Models\Product;
use Illuminate\Http\Request;

class ShopController extends Controller
{
    public function index(Request $request)
    {
        $tag = (string) $request->query('tag', '');
        $term = (string) $request->query('q', '');
        $q = Product::query()->orderBy('name');
        if ($tag !== '') {
            $q->where('tags', 'like', '%"'.$tag.'"%');
        }
        if ($term !== '') {
            $like = '%'.addcslashes($term, '\\%_').'%';
            $q->whereRaw("(name LIKE ? ESCAPE '\\' OR description LIKE ? ESCAPE '\\')", [$like, $like]);
        }

        return view('shop.index', ['products' => $q->paginate(12), 'tag' => $tag, 'q' => $term]);
    }

    public function show(string $slug)
    {
        return view('shop.show', ['product' => Product::where('slug', $slug)->firstOrFail()]);
    }

    public function cart(Request $request)
    {
        $cart = $request->session()->get('cart', []);
        $products = Product::whereIn('id', array_keys($cart))->orderBy('id')->get()->map(fn ($p) => [$p, $cart[$p->id]]);

        return view('shop.cart', ['lines' => $products]);
    }

    public function add(Request $request)
    {
        $data = $request->validate(['product_id' => 'required|exists:products,id']);
        $cart = $request->session()->get('cart', []);
        $cart[(int) $data['product_id']] = ($cart[(int) $data['product_id']] ?? 0) + 1;
        $request->session()->put('cart', $cart);

        // Lane-prefixed pages (/lane/<lane>/...) are rendered by lanes that cannot consume a flash; they show the cart count instead.
        $back = back();

        return str_contains((string) $request->headers->get('referer'), '/lane/') ? $back : $back->with('status', 'Added to cart (the Rust and Go lanes can read this cart from the shared session).');
    }

    public function clear(Request $request)
    {
        $request->session()->forget('cart');

        return back();
    }

    public function checkout(Request $request)
    {
        $cart = $request->session()->get('cart', []);
        abort_if(! $cart, 422, 'Cart is empty');
        RecordLaneEvent::dispatch('php', 'checkout', ['items' => array_sum($cart), 'user_id' => $request->user()?->id]);
        $request->session()->forget('cart');

        return redirect()->route('demo.queue')->with('status', 'Order queued: a Laravel worker will record it.');
    }
}
