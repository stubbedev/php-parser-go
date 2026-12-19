<?php
namespace app\models;

use yii\db\ActiveRecord;

/**
 * @property int $id
 * @property int $user_id
 * @property float $total
 */
class Order extends ActiveRecord
{
    public function getUser()
    {
        return $this->hasOne('app\models\User', ['id' => 'user_id']);
    }

    public function getCustomer()
    {
        return $this->getUser();
    }
}
