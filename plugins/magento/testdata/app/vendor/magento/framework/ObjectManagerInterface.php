<?php

namespace Magento\Framework;

interface ObjectManagerInterface
{
    /**
     * @param string $type
     * @return mixed
     */
    public function create($type, array $arguments = []);

    /**
     * @param string $type
     * @return mixed
     */
    public function get($type);
}
