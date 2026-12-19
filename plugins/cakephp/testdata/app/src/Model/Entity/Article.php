<?php
declare(strict_types=1);

namespace App\Model\Entity;

use Cake\ORM\Entity;

/**
 * @property int $id
 * @property string $title
 */
class Article extends Entity
{
    protected function _getTitleUpper(): string
    {
        return strtoupper($this->title);
    }
}
