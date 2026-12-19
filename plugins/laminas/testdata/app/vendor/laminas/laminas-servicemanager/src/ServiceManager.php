<?php

namespace Laminas\ServiceManager;

class ServiceManager implements ServiceLocatorInterface
{
    /** @var array<string, string> */
    protected $aliases = [];

    /** @var array<string, string> */
    protected $factories = [];

    /** @return mixed */
    public function get(string $id)
    {
        return null;
    }

    public function has(string $id): bool
    {
        return false;
    }

    /** @return mixed */
    public function build($name, ?array $options = null)
    {
        return null;
    }
}
