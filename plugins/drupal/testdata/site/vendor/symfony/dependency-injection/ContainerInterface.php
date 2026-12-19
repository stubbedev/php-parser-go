<?php

namespace Symfony\Component\DependencyInjection;

interface ContainerInterface extends \Psr\Container\ContainerInterface
{
    public function get(string $id, int $invalidBehavior = 1): ?object;
}
