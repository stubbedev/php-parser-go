<?php

namespace Magento\Framework\TestFramework\Unit\Helper;

class ObjectManager
{
    /**
     * @param string $className
     * @return object
     */
    public function getObject($className, array $arguments = [])
    {
        return new $className();
    }
}
