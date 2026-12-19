<?php
declare(strict_types=1);

namespace Blog\Model\Behavior;

use Cake\ORM\Behavior;

class SluggableBehavior extends Behavior
{
    public function slug(string $text): string
    {
        return $text;
    }
}
