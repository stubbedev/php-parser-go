<?php
namespace yii\db;

abstract class BaseActiveRecord extends \yii\base\Component
{
    /**
     * @param mixed $condition
     * @return static|null
     */
    public static function findOne($condition)
    {
        return null;
    }

    /**
     * @param string $class
     * @param array $link
     * @return ActiveQueryInterface
     */
    public function hasOne($class, $link)
    {
        return new ActiveQuery($class);
    }

    /**
     * @param string $class
     * @param array $link
     * @return ActiveQueryInterface
     */
    public function hasMany($class, $link)
    {
        return new ActiveQuery($class);
    }

    /**
     * @return bool
     */
    public function save()
    {
        return true;
    }
}
