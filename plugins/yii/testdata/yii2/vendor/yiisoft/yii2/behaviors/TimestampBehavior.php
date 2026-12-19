<?php
namespace yii\behaviors;

class TimestampBehavior extends \yii\base\Behavior
{
    /**
     * @var string
     */
    public $createdAtAttribute = 'created_at';

    /**
     * @param string $attribute
     */
    public function touch($attribute): void
    {
    }
}
