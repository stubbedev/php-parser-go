<?php
namespace yii\db;

class ActiveRecord extends BaseActiveRecord
{
    /**
     * @return ActiveQuery the newly created ActiveQuery instance.
     */
    public static function find()
    {
        return new ActiveQuery(get_called_class());
    }
}
