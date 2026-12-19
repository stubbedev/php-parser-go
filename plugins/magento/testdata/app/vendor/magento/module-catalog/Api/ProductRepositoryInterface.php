<?php

namespace Magento\Catalog\Api;

interface ProductRepositoryInterface
{
    /**
     * @param string $sku
     * @return \Magento\Catalog\Api\Data\ProductInterface
     */
    public function get($sku);
}
