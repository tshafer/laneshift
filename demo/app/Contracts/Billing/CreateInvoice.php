<?php

namespace App\Contracts\Billing;

use Laneshift\Attributes\Contract;
use Laneshift\Attributes\Doc;
use Laneshift\Attributes\Field;
use Laneshift\Attributes\MapError;

#[Contract('billing.invoice.create', method: 'POST', path: '/api/billing/invoices', response: CreateResponse::class,
    name: 'CreateInvoice', status: 201, sideEffects: 'writes', timeoutMs: 5000)]
#[MapError(DuplicateInvoice::class, 409, 'invoice.duplicate', 'An open invoice for :customer already exists.')]
#[Doc('Create a draft invoice. Validation errors are Laravel 422s.')]
final class CreateRequest
{
    #[Field(rules: 'required|string|min:2|max:60', example: 'Acme Ltd')]
    public string $customer;

    #[Field(rules: 'in:USD,EUR')]
    public string $currency = 'USD';

    #[Field(rules: 'required|array|min:1', items: LineInput::class)]
    public array $lines;

    public ?string $note;
}

final class CreateResponse
{
    public int $id;

    public string $number;

    public InvoiceStatus $status;

    public int $total_cents;
}
