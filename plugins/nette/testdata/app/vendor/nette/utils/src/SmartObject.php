<?php

namespace Nette;

trait SmartObject
{
    /** @param mixed[] $args */
    public function __call(string $name, array $args): mixed
    {
        return null;
    }

    public function &__get(string $name): mixed
    {
        $value = null;
        return $value;
    }

    public function __set(string $name, mixed $value): void
    {
    }
}
