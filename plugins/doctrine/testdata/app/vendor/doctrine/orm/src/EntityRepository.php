<?php
namespace Doctrine\ORM;

use Doctrine\Common\Collections\AbstractLazyCollection;
use Doctrine\Common\Collections\Criteria;
use Doctrine\Common\Collections\Selectable;
use Doctrine\Persistence\ObjectRepository;

/**
 * @template T of object
 * @template-implements Selectable<int,T>
 * @template-implements ObjectRepository<T>
 */
class EntityRepository implements ObjectRepository, Selectable
{
    public function createQueryBuilder(string $alias, string|null $indexBy = null): QueryBuilder
    {
        return new QueryBuilder();
    }

    /** @phpstan-return ?T */
    public function find(mixed $id, int|null $lockMode = null, int|null $lockVersion = null): object|null
    {
        return null;
    }

    /** @phpstan-return list<T> */
    public function findAll(): array
    {
        return [];
    }

    /** @phpstan-return list<T> */
    public function findBy(array $criteria, array|null $orderBy = null, int|null $limit = null, int|null $offset = null): array
    {
        return [];
    }

    /** @phpstan-return T|null */
    public function findOneBy(array $criteria, array|null $orderBy = null): object|null
    {
        return null;
    }

    /** @phpstan-return 0|positive-int */
    public function count(array $criteria = []): int
    {
        return 0;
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

    /** @phpstan-return AbstractLazyCollection<int, T>&Selectable<int, T> */
    public function matching(Criteria $criteria): AbstractLazyCollection&Selectable
    {
        throw new \LogicException();
    }
}
