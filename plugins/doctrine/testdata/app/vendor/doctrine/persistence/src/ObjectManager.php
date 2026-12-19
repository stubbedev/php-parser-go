<?php
namespace Doctrine\Persistence;

interface ObjectManager
{
    /**
     * @phpstan-param class-string<T> $className
     * @phpstan-return T|null
     * @template T of object
     */
    public function find(string $className, mixed $id): object|null;

    public function persist(object $object): void;

    public function flush(): void;

    /**
     * @phpstan-param class-string<T> $className
     * @phpstan-return ObjectRepository<T>
     * @template T of object
     */
    public function getRepository(string $className): ObjectRepository;
}
