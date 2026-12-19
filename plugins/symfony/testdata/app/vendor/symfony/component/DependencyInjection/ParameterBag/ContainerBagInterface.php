<?php
namespace Symfony\Component\DependencyInjection\ParameterBag;

use Psr\Container\ContainerInterface;

interface ContainerBagInterface extends ContainerInterface
{
    public function all(): array;
}
