<?php

namespace Vendor\Shop\Model;

use Magento\Framework\DataObject;

class Thing extends DataObject
{
    public function getLabel(): string
    {
        return 'thing';
    }
}
