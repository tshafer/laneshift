<?php

namespace App\Contracts\Billing;

use Illuminate\Database\Eloquent\ModelNotFoundException;
use Laneshift\Attributes\Contract;
use Laneshift\Attributes\Doc;
use Laneshift\Attributes\Field;
use Laneshift\Attributes\MapError;

#[Contract('billing.invoice.find', method: 'GET', path: '/api/billing/invoices/{id}', response: FindResponse::class,
    name: 'FindInvoice', sideEffects: 'none', shadowSafe: true, timeoutMs: 2000, lane: 'rust', shadow: true)]
#[MapError(ModelNotFoundException::class, 404, 'invoice.not_found', 'Invoice :id was not found.')]
#[Doc('Fetch one invoice with its lines.')]
final class FindRequest
{
    #[Field(rules: 'required|integer|min:1', example: 1)]
    public int $id;
}

final class FindResponse
{
    public int $id;

    public string $number;

    public string $customer;

    public InvoiceStatus $status;

    public int $total_cents;

    #[Doc('Free text, null when none.')]
    public ?string $note;

    public string $issued_on;

    /** @var LineItem[] */
    #[Field(items: LineItem::class)]
    public array $lines;
}
