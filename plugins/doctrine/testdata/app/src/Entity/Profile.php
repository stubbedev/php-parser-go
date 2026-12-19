<?php
namespace App\Entity;

use Doctrine\ORM\Mapping\Column;
use Doctrine\ORM\Mapping\Entity;
use Doctrine\ORM\Mapping\Id;

#[Entity]
class Profile
{
    #[Id, Column(type: 'integer')]
    private int $id;

    #[Column(type: 'text', nullable: true)]
    private ?string $bio = null;

    public function __construct(
        #[Column(type: 'smallint')]
        private int $age,
        private string $unmapped = '',
    ) {
    }
}
