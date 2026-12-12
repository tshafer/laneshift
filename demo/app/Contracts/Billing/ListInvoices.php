<?php

namespace App\Contracts\Billing;

use Laneshift\Attributes\Contract;
use Laneshift\Attributes\Doc;
use Laneshift\Attributes\Field;

#[Contract('billing.invoice.list', method: 'GET', path: '/api/billing/invoices', response: ListResponse::class,
    name: 'ListInvoices', sideEffects: 'none', shadowSafe: true, timeoutMs: 3000, lane: 'go', cache: ['ttl' => 30, 'tags' => ['invoices']])]
#[Doc('Paginated invoices, optionally filtered by status.')]
final class ListRequest
{
    #[Field(rules: 'integer|min:1')]
    public int $page = 1;

    #[Field(rules: 'integer|min:1|max:50')]
    public int $per_page = 10;

    public ?InvoiceStatus $status;
}

final class ListResponse
{
    /** @var InvoiceSummary[] */
    #[Field(items: InvoiceSummary::class)]
    public array $data;

    public PageMeta $meta;
}
