<?php

namespace Magento\Catalog\Model;

use Magento\Catalog\Api\Data\ProductInterface;
use Magento\Framework\Model\AbstractModel;

class Product extends AbstractModel implements ProductInterface
{
    public function getSku()
    {
        return (string) $this->getData('sku');
    }

    public function getExtensionAttributes()
    {
        return $this->getData('extension_attributes');
    }

    public function setExtensionAttributes(\Magento\Catalog\Api\Data\ProductExtensionInterface $extensionAttributes)
    {
        return $this->setData('extension_attributes', $extensionAttributes);
    }

    public function getFinalPrice(): float
    {
        return 1.0;
    }
}
