<?php

namespace Nette\DI;

class Container
{
    public function getService(string $name): object
    {
        return $this;
    }

    public function getByName(string $name): object
    {
        return $this;
    }

    /**
     * @template T of object
     * @param  class-string<T>  $type
     * @return ($throw is true ? T : ?T)
     */
    public function getByType(string $type, bool $throw = true): ?object
    {
        return null;
    }
}
