<?php

namespace Vendor\Shop\Api\Data;

interface StockInterface extends \Magento\Framework\Api\ExtensibleDataInterface
{
    /**
     * @return int
     */
    public function getQty();

    /**
     * @return \Vendor\Shop\Api\Data\StockExtensionInterface|null
     */
    public function getExtensionAttributes();
}
