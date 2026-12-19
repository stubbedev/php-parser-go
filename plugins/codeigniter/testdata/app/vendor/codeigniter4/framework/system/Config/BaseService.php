<?php

namespace CodeIgniter\Config;

class BaseService
{
    /**
     * @return object
     */
    protected static function getSharedInstance(string $key, ...$params)
    {
        return new \stdClass();
    }

    public static function get(string $key): ?object
    {
        return null;
    }

    public static function __callStatic(string $name, array $arguments)
    {
        return null;
    }
}
