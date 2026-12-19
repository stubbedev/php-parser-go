<?php
declare(strict_types=1);

namespace App\Model\Table;

use App\Model\Entity\Remark;
use Cake\ORM\Table;

class CommentsTable extends Table
{
    public function initialize(array $config): void
    {
        $this->setEntityClass(Remark::class);
    }
}
