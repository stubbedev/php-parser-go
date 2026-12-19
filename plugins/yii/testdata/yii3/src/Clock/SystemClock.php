<?php
namespace App\Clock;

final class SystemClock
{
    public function now(): int
    {
        return time();
    }
}
