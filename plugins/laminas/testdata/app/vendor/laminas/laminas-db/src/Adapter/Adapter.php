<?php

namespace Laminas\Db\Adapter;

use Laminas\Db\ResultSet;

class Adapter
{
    /**
     * @param string|array<mixed>|ParameterContainer $parametersOrQueryMode
     * @return Driver\StatementInterface|ResultSet\ResultSet
     */
    public function query(string $sql, $parametersOrQueryMode = 'prepare', ?ResultSet\ResultSetInterface $resultPrototype = null)
    {
        return new ResultSet\ResultSet();
    }
}
