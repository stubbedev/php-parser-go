<?php

namespace App;

final class Billing
{
    public function __construct(private Invoices $invoices, private Clock $clock) {}

    public function due(int $id): ?Invoice
    {
        return $this->clock->now() > 0 ? $this->invoices->find($id) : null;
    }
}
