<?php

namespace Magento\Catalog\Api\Data;

interface ProductSearchResultsInterface extends \Magento\Framework\Api\SearchResultsInterface
{
    /**
     * @return \Magento\Catalog\Api\Data\ProductInterface[]
     */
    public function getItems();
}
