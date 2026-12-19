<?php

namespace Laminas\ServiceManager;

use Psr\Container\ContainerInterface;

interface ServiceLocatorInterface extends ContainerInterface
{
    /**
     * @param string $name
     * @param null|array<mixed> $options
     * @return mixed
     */
    public function build($name, ?array $options = null);
}
