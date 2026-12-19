<?php
namespace Doctrine\Persistence;

interface ManagerRegistry
{
    public function getManager(string|null $name = null): ObjectManager;

    /**
     * @phpstan-param class-string<T> $persistentObject
     * @phpstan-return ObjectRepository<T>
     * @template T of object
     */
    public function getRepository(string $persistentObject, string|null $persistentManagerName = null): ObjectRepository;
}
