<?php

namespace Vendor\Shop\Model;

use Vendor\Shop\Api\Data\StockInterface;

class Stock extends \Magento\Framework\Model\AbstractModel implements StockInterface
{
    public function getQty()
    {
        return 0;
    }

    public function getExtensionAttributes()
    {
        return null;
    }
}
