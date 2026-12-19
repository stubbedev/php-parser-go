<?php

namespace Laminas\Mvc\Controller\Plugin;

class Params extends AbstractPlugin
{
    /**
     * @param string $param
     * @return mixed
     */
    public function __invoke($param = null, mixed $default = null)
    {
        return $this;
    }

    public function fromRoute(?string $param = null, mixed $default = null): mixed
    {
        return $default;
    }
}
