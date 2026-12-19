<?php
namespace Doctrine\Bundle\DoctrineBundle\Repository;

use Doctrine\ORM\EntityRepository;
use Doctrine\Persistence\ManagerRegistry;

/**
 * @template T of object
 * @template-extends EntityRepository<T>
 */
class ServiceEntityRepository extends EntityRepository
{
    /** @param class-string<T> $entityClass */
    public function __construct(ManagerRegistry $registry, string $entityClass)
    {
    }

    public function find(mixed $id, int|null $lockMode = null, int|null $lockVersion = null): object|null
    {
        return null;
    }
}
