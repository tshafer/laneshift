<?php

namespace Laneshift\Tests\Fixtures\Contracts;

use Illuminate\Database\Eloquent\ModelNotFoundException;
use Laneshift\Attributes\Contract;
use Laneshift\Attributes\Doc;
use Laneshift\Attributes\Field;
use Laneshift\Attributes\Handles;
use Laneshift\Attributes\MapError;

enum Color: string
{
    case Red = 'red';
    case Blue = 'blue';
}

final class PartIn
{
    public string $sku;

    public int $qty;
}

final class Part
{
    public string $sku;

    public int $qty;
}

#[Contract('shop.widget.find', method: 'GET', path: '/t/widgets/{id}', response: WidgetResponse::class, name: 'FindWidget', sideEffects: 'none', shadowSafe: true, lane: 'rust', shadow: true, cache: ['ttl' => 30, 'tags' => ['widgets']])]
#[MapError(ModelNotFoundException::class, 404, 'widget.not_found', 'Widget :id was not found.')]
final class FindWidgetRequest
{
    #[Field(rules: 'required|integer|min:1')]
    public int $id;

    public int $page = 1;
}

final class WidgetResponse
{
    public int $id;

    #[Doc('Optional label')]
    public ?string $label;

    public Color $color;

    public float $weight;

    /** @var Part[] */
    #[Field(items: Part::class)]
    public array $parts;

    #[Field(items: 'string')]
    public array $tags;
}

#[Contract('shop.widget.create', method: 'POST', path: '/t/widgets', response: WidgetResponse::class, name: 'CreateWidget', status: 201, sideEffects: 'writes')]
final class CreateWidgetRequest
{
    #[Field(rules: 'required|string|min:3')]
    public string $label;

    public Color $color;

    #[Field(items: PartIn::class, rules: 'required|array|min:1')]
    public array $parts;
}

#[Handles('shop.widget.find')]
final class FindWidgetHandler
{
    public function __invoke(FindWidgetRequest $r): WidgetResponse
    {
        if ($r->id > 100) {
            throw new ModelNotFoundException;
        }
        $o = new WidgetResponse;
        $o->id = $r->id;
        $o->label = null;
        $o->color = Color::Blue;
        $o->weight = 2.0;
        $o->parts = [];
        $o->tags = ['a'];

        return $o;
    }
}

#[Handles('shop.widget.create')]
final class CreateWidgetHandler
{
    public function __invoke(CreateWidgetRequest $r): WidgetResponse
    {
        $o = new WidgetResponse;
        $o->id = 7;
        $o->label = $r->label;
        $o->color = $r->color;
        $o->weight = 1.5;
        $o->parts = array_map(function ($p) { $x = new Part; $x->sku = $p->sku; $x->qty = $p->qty; return $x; }, $r->parts);
        $o->tags = [];

        return $o;
    }
}
