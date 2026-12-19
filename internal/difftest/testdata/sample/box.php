<?php

namespace Sample;

class Box
{
    public ?Box $next = null;

    public function value(): int
    {
        return 1;
    }

    public function chain(): void
    {
        $this
            ->next
            ->value();
        $this
            ->missing();
        echo $undefined;
    }

    public function name(): string
    {
        return $this->value();
    }

    public function items(): array
    {
        return [];
    }
}

function caller(Box $box): void
{
    $box->value(1);
    strlen($box);
    if (rand(0, 1)) {
        $maybe = 1;
    }
    echo $maybe;
    echo $box->size;
    unknown_function();
}
