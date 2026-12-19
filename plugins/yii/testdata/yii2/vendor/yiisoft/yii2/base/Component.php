<?php
namespace yii\base;

class Component extends BaseObject
{
    /**
     * @return array
     */
    public function behaviors()
    {
        return [];
    }

    public function __call($name, $params)
    {
        return null;
    }
}
