<?php
namespace Yiisoft\Di;

use Psr\Container\ContainerInterface;

final class Container implements ContainerInterface
{
    /**
     * @return mixed
     */
    public function get(string $id)
    {
        return null;
    }

    public function has(string $id): bool
    {
        return false;
    }
}
