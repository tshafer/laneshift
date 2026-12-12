<?php

use Laneshift\Contracts\Emit\Rust;
use Laneshift\Contracts\Reader;

function demoModel(): array
{
    return Reader::read(['contracts' => ['paths' => [__DIR__.'/../demo/app/Contracts']]]);
}

it('emits the Rust lane code for the demo contracts', function () {
    $rs = Rust::render(demoModel());
    expect($rs)
        ->toContain('// @generated')
        ->toContain('pub struct FindInvoiceRequest {')
        ->toContain('pub note: Option<String>,')
        ->toContain('pub lines: Vec<LineItem>,')
        ->toContain('pub enum FindInvoiceError {')
        ->toContain('InvoiceNotFound,')
        ->toContain('code: "invoice.not_found"')
        ->toContain('message: "Invoice :id was not found."')
        ->toContain('pub trait FindInvoice: Send + Sync + \'static {')
        ->toContain('pub fn register_find_invoice<S, H>(router: Router<S>, h: Arc<H>) -> Router<S>')
        ->toContain('"/api/billing/invoices/{id}"')
        ->toContain('status: 201,')
        ->toContain('("lines.*.qty", "required|integer|min:1|max:100")')
        ->toContain('("currency", "\"USD\"")');
});

it('keeps demo/lanes/rust/src/contracts.rs in sync with the contracts', function () {
    expect(file_get_contents(__DIR__.'/../demo/lanes/rust/src/contracts.rs'))->toBe(Rust::render(demoModel()));
});
