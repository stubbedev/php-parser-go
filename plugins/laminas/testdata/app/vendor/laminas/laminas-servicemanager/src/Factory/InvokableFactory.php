<?php

namespace Laminas\ServiceManager\Factory;

use Psr\Container\ContainerInterface;

final class InvokableFactory
{
    /** @return object */
    public function __invoke(ContainerInterface $container, string $requestedName, ?array $options = null)
    {
        return new $requestedName();
    }
}
