<?php
namespace app\models;

use app\behaviors\SoftDeleteBehavior;
use yii\behaviors\TimestampBehavior;
use yii\db\ActiveRecord;
use yii\web\IdentityInterface;

/**
 * @property int $id
 * @property string $username
 */
class User extends ActiveRecord implements IdentityInterface
{
    public static function find()
    {
        return new UserQuery(get_called_class());
    }

    public function behaviors()
    {
        return array_merge(parent::behaviors(), [
            TimestampBehavior::class,
            'soft' => [
                'class' => SoftDeleteBehavior::class,
                'deletedAttribute' => 'removed_at',
            ],
        ]);
    }

    public function getId()
    {
        return $this->id;
    }

    /**
     * @return \yii\db\ActiveQuery
     */
    public function getOrders()
    {
        return $this->hasMany(Order::class, ['user_id' => 'id'])->where(['active' => 1]);
    }

    public function getProfile()
    {
        return $this->hasOne(Profile::className(), ['user_id' => 'id']);
    }

    public function getFullName(): string
    {
        return $this->username;
    }

    public function getLabel(string $prefix): string
    {
        return $prefix . $this->username;
    }
}
