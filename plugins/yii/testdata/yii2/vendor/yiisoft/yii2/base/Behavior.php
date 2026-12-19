<?php
namespace yii\base;

class Behavior extends BaseObject
{
    /**
     * @var Component|null
     */
    public $owner;

    /**
     * @return array
     */
    public function events()
    {
        return [];
    }
}
