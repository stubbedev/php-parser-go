<?php
namespace App\Repository;

use Doctrine\ORM\EntityRepository;

class PostRepository extends EntityRepository
{
    public function popular(): array
    {
        $found = $this->findBy(['views' => 100]);
        $one = $this->find(1);
        return $found;
    }
}
