<?php
namespace yii\db;

interface ActiveQueryInterface
{
    /**
     * @return $this
     */
    public function asArray($value = true);
}
