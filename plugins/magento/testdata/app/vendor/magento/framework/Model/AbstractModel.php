<?php

namespace Magento\Framework\Model;

use Magento\Framework\DataObject;

abstract class AbstractModel extends DataObject
{
    /**
     * @return int|null
     */
    public function getId()
    {
        return $this->getData('id');
    }
}
