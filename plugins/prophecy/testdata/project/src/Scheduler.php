<?php

namespace App;

class Scheduler
{
    public function __construct(private Clock $clock) {}

    public function due(int $at): bool
    {
        return $this->clock->now() >= $at;
    }
}
