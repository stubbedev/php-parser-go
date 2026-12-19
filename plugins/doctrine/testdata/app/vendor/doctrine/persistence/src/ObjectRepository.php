<?php
namespace Doctrine\Persistence;

/**
 * @template-covariant T of object
 */
interface ObjectRepository
{
    /** @phpstan-return T|null */
    public function find(mixed $id): object|null;

    /** @phpstan-return list<T> */
    public function findAll(): array;

    /**
     * @param array<string, mixed> $criteria
     * @param array<string, string>|null $orderBy
     * @phpstan-return list<T>
     */
    public function findBy(array $criteria, array|null $orderBy = null, int|null $limit = null, int|null $offset = null): array;

    /**
     * @param array<string, mixed> $criteria
     * @phpstan-return T|null
     */
    public function findOneBy(array $criteria): object|null;

    /** @phpstan-return class-string<T> */
    public function getClassName(): string;
}
