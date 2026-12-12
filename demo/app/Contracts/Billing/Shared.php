<?php

namespace App\Contracts\Billing;

use Laneshift\Attributes\Doc;
use Laneshift\Attributes\Field;

#[Doc('Lifecycle of an invoice.')]
enum InvoiceStatus: string
{
    case Draft = 'draft';
    case Open = 'open';
    case Paid = 'paid';
    case Void = 'void';
}

#[Doc('One invoiced line.')]
final class LineItem
{
    public string $sku;

    public int $qty;

    #[Doc('Price of one unit in cents.')]
    public int $unit_cents;
}

#[Doc('Page position of a list response.')]
final class PageMeta
{
    public int $current_page;

    public int $per_page;

    public int $total;

    public int $last_page;
}

final class InvoiceSummary
{
    public int $id;

    public string $number;

    public string $customer;

    public InvoiceStatus $status;

    public int $total_cents;
}

#[Doc('A line the client wants on a new invoice.')]
final class LineInput
{
    #[Field(rules: 'required|string|min:2|max:32', example: 'SKU-100')]
    public string $sku;

    #[Field(rules: 'required|integer|min:1|max:100')]
    public int $qty;

    #[Field(rules: 'required|integer|min:0')]
    public int $unit_cents;
}
