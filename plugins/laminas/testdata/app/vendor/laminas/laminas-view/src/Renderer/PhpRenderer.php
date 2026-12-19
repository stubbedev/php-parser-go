<?php

namespace Laminas\View\Renderer;

class PhpRenderer
{
    /** @return mixed */
    public function plugin(string $name, ?array $options = null)
    {
        return null;
    }

    /** @return mixed */
    public function __call(string $method, array $argv)
    {
        return null;
    }
}
