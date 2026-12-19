<?php

namespace Laminas\Mvc\Service;

use Psr\Container\ContainerInterface;

class ConfigFactory
{
    /** @return array<string, mixed> */
    public function __invoke(ContainerInterface $container, string $name, ?array $options = null)
    {
        return [];
    }
}
