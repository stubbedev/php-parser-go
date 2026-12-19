<?php

namespace App;

abstract class Gateway
{
    abstract public function charge(Invoice $invoice): bool;
}
