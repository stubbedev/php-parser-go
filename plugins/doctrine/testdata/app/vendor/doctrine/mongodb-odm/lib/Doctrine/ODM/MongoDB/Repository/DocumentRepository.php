<?php
namespace Doctrine\ODM\MongoDB\Repository;

use Doctrine\Persistence\ObjectRepository;

/**
 * @template T of object
 * @template-implements ObjectRepository<T>
 */
class DocumentRepository implements ObjectRepository
{
    /** @return T|null */
    public function find(mixed $id, int $lockMode = 0, int|null $lockVersion = null): object|null
    {
        return null;
    }

    /** @return list<T> */
    public function findAll(): array
    {
        return [];
    }

    /** @return list<T> */
    public function findBy(array $criteria, array|null $sort = null, int|null $limit = null, int|null $skip = null): array
    {
        return [];
    }

    /** @return T|null */
    public function findOneBy(array $criteria, array|null $sort = null): object|null
    {
        return null;
    }

    public function __call(string $method, array $arguments): mixed
    {
        return null;
    }

    /** @return class-string<T> */
    public function getClassName(): string
    {
        return '';
    }
}
