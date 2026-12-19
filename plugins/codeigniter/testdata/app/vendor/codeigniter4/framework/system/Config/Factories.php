<?php

namespace CodeIgniter\Config;

class Factories
{
    public static function __callStatic(string $component, array $arguments)
    {
        return null;
    }

    public static function get(string $component, string $alias): ?object
    {
        return null;
    }
}
