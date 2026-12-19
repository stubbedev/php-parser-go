<?php

namespace App;

interface Logger
{
    public function log(string $message): void;
}
