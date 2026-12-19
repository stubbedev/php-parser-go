<?php

namespace Nette\Application\UI;

abstract class Component extends \Nette\ComponentModel\Container implements \ArrayAccess
{
    use \Nette\ComponentModel\ArrayAccess;

    /** @var array<callable(self): void> */
    public array $onAnchor = [];

    public function offsetExists($name): bool
    {
        return true;
    }

    public function offsetSet($name, $component): void
    {
    }

    public function offsetUnset($name): void
    {
    }
}
