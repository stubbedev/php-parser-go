<?php

namespace Nette\Utils;

class Html
{
    /** @param mixed[] $args */
    public function __call(string $m, array $args): mixed
    {
        return $this;
    }

    public function &__get(string $name): mixed
    {
        $value = null;
        return $value;
    }

    public static function el(string $name): static
    {
        return new static();
    }
}
