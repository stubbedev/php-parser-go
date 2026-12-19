<?php

namespace App;

class Invoice
{
    public function __construct(private int $total) {}

    public function total(): int
    {
        return $this->total;
    }
}
