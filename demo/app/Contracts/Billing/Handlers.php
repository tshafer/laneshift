<?php

namespace App\Contracts\Billing;

use Laneshift\Attributes\Handles;

#[Handles('billing.invoice.find')]
final class FindHandler
{
    public function __invoke(FindRequest $r): FindResponse
    {
        $row = Store::find($r->id);
        $o = new FindResponse;
        $o->id = $row['id'];
        $o->number = $row['number'];
        $o->customer = $row['customer'];
        $o->status = InvoiceStatus::from($row['status']);
        $o->total_cents = Store::total($row['lines']);
        $o->note = $row['note'];
        $o->issued_on = $row['issued_on'];
        $o->lines = array_map(function ($l) {
            $i = new LineItem;
            [$i->sku, $i->qty, $i->unit_cents] = [$l['sku'], $l['qty'], $l['unit_cents']];

            return $i;
        }, $row['lines']);

        return $o;
    }
}

#[Handles('billing.invoice.list')]
final class ListHandler
{
    public function __invoke(ListRequest $r): ListResponse
    {
        $rows = array_values(array_filter(Store::all(), fn ($x) => ! isset($r->status) || $r->status === null || $x['status'] === $r->status->value));
        $total = count($rows);
        $page = array_slice($rows, ($r->page - 1) * $r->per_page, $r->per_page);
        $o = new ListResponse;
        $o->data = array_map(function ($x) {
            $s = new InvoiceSummary;
            [$s->id, $s->number, $s->customer, $s->status, $s->total_cents] = [$x['id'], $x['number'], $x['customer'], InvoiceStatus::from($x['status']), Store::total($x['lines'])];

            return $s;
        }, $page);
        $m = new PageMeta;
        [$m->current_page, $m->per_page, $m->total, $m->last_page] = [$r->page, $r->per_page, $total, max(1, (int) ceil($total / $r->per_page))];
        $o->meta = $m;

        return $o;
    }
}

#[Handles('billing.invoice.create')]
final class CreateHandler
{
    public function __invoke(CreateRequest $r): CreateResponse
    {
        foreach (Store::all() as $x) {
            if ($x['customer'] === $r->customer && $x['status'] === 'open') {
                throw new DuplicateInvoice;
            }
        }
        $lines = array_map(fn ($l) => ['sku' => $l->sku, 'qty' => $l->qty, 'unit_cents' => $l->unit_cents], $r->lines);
        $id = max(array_column(Store::all(), 'id')) + 1;
        $number = sprintf('INV-%04d', $id);
        Store::add(['id' => $id, 'number' => $number, 'customer' => $r->customer, 'status' => 'draft', 'note' => $r->note ?? null, 'issued_on' => '2026-06-01', 'lines' => $lines]);
        $o = new CreateResponse;
        [$o->id, $o->number, $o->status, $o->total_cents] = [$id, $number, InvoiceStatus::Draft, Store::total($lines)];

        return $o;
    }
}
