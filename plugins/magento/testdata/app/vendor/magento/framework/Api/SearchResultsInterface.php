<?php

namespace Magento\Framework\Api;

interface SearchResultsInterface
{
    /**
     * @return \Magento\Framework\Api\ExtensibleDataInterface[]
     */
    public function getItems();

    /**
     * @return int
     */
    public function getTotalCount();
}
