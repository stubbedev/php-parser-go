<?php
namespace Doctrine\ODM\MongoDB;

use Doctrine\ODM\MongoDB\Repository\DocumentRepository;
use Doctrine\Persistence\ObjectManager;

class DocumentManager implements ObjectManager
{
    public function find(string $className, mixed $id): object|null
    {
        return null;
    }

    public function persist(object $object): void
    {
    }

    public function flush(): void
    {
    }

    /**
     * @param class-string<T> $className
     * @return DocumentRepository<T>
     * @template T of object
     */
    public function getRepository(string $className): DocumentRepository
    {
        return new DocumentRepository();
    }
}
