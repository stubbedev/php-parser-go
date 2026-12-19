<?php

namespace App;

interface Invoices
{
    public function find(int $id): ?Invoice;
}
