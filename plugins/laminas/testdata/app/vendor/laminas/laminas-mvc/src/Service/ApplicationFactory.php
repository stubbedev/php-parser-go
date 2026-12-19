<?php

namespace Laminas\Mvc\Service;

use Laminas\Mvc\Application;
use Psr\Container\ContainerInterface;

class ApplicationFactory
{
    /** @return Application */
    public function __invoke(ContainerInterface $container, string $name, ?array $options = null)
    {
        return new Application();
    }
}
