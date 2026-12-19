<?php
namespace app\behaviors;

use yii\base\Behavior;

class SoftDeleteBehavior extends Behavior
{
    /**
     * @var string
     */
    public $deletedAttribute = 'deleted_at';

    public function softDelete(bool $force = false): bool
    {
        return true;
    }

    public function getIsDeleted(): bool
    {
        return false;
    }
}
