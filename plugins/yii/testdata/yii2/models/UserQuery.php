<?php
namespace app\models;

use yii\db\ActiveQuery;

class UserQuery extends ActiveQuery
{
    /**
     * @return $this
     */
    public function active()
    {
        return $this->where(['status' => 1]);
    }
}
