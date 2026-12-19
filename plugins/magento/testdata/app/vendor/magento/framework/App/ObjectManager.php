<?php

namespace Magento\Framework\App;

use Magento\Framework\ObjectManagerInterface;

class ObjectManager implements ObjectManagerInterface
{
    public static function getInstance(): ObjectManagerInterface
    {
        return new self();
    }

    public function create($type, array $arguments = [])
    {
        return null;
    }

    public function get($type)
    {
        return null;
    }
}
