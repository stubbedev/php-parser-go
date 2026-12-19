<?php

namespace Laminas\Mvc\Controller;

abstract class AbstractController
{
    /** @return mixed */
    public function plugin(string $name, ?array $options = null)
    {
        return null;
    }

    /** @return mixed */
    public function __call(string $method, array $params)
    {
        return null;
    }
}
