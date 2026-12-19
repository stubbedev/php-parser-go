<?php

namespace Magento\Framework\Api;

abstract class AbstractSimpleObject
{
    protected $_data;

    public function __construct(array $data = [])
    {
        $this->_data = $data;
    }

    /**
     * @return array
     */
    public function __toArray()
    {
        return $this->_data;
    }
}
