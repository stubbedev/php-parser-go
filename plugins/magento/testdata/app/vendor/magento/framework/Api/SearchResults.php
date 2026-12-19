<?php

namespace Magento\Framework\Api;

class SearchResults extends AbstractSimpleObject implements SearchResultsInterface
{
    public function getItems()
    {
        return $this->_data['items'] ?? [];
    }

    public function getTotalCount()
    {
        return $this->_data['total_count'] ?? 0;
    }
}
