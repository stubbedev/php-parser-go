<?php
namespace Doctrine\ORM;

use Doctrine\DBAL\Connection;
use Doctrine\Persistence\ObjectManager;

interface EntityManagerInterface extends ObjectManager
{
    /**
     * @param class-string<T> $className
     * @return EntityRepository<T>
     * @template T of object
     */
    public function getRepository(string $className): EntityRepository;

    public function createQueryBuilder(): QueryBuilder;

    public function createQuery(string $dql = ''): Query;

    public function getConnection(): Connection;

    /**
     * @param class-string<T> $entityName
     * @return T|null
     * @template T of object
     */
    public function getReference(string $entityName, mixed $id): object|null;
}
