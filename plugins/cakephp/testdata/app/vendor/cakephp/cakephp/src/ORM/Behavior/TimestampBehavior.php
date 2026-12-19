<?php
namespace Cake\ORM\Behavior;

use Cake\Datasource\EntityInterface;
use Cake\ORM\Behavior;

class TimestampBehavior extends Behavior
{
    public function touch(EntityInterface $entity, string $eventName = 'Model.beforeSave'): bool
    {
        return true;
    }
}
