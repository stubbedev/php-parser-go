<?php
namespace Symfony\Component\DependencyInjection\ParameterBag;

interface ParameterBagInterface
{
    public function get(string $name): array|bool|string|int|float|\UnitEnum|null;

    public function has(string $name): bool;
}
