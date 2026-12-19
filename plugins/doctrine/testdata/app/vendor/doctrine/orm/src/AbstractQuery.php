<?php
namespace Doctrine\ORM;

abstract class AbstractQuery
{
    public const HYDRATE_OBJECT = 1;
    public const HYDRATE_ARRAY = 2;
    public const HYDRATE_SCALAR = 3;

    public function getResult(string|int $hydrationMode = self::HYDRATE_OBJECT): mixed
    {
        return null;
    }

    /** @return mixed[] */
    public function getArrayResult(): array
    {
        return [];
    }

    public function getOneOrNullResult(string|int|null $hydrationMode = null): mixed
    {
        return null;
    }

    public function getSingleResult(string|int|null $hydrationMode = null): mixed
    {
        return null;
    }

    public function getSingleScalarResult(): mixed
    {
        return null;
    }

    /** @return iterable<mixed> */
    public function toIterable(iterable $parameters = [], string|int|null $hydrationMode = null): iterable
    {
        return [];
    }

    public function execute(mixed $parameters = null, string|int|null $hydrationMode = null): mixed
    {
        return null;
    }

    /** @return $this */
    public function setParameter(string|int $key, mixed $value, mixed $type = null): static
    {
        return $this;
    }
}
