<?php
namespace Doctrine\Common\Collections;

/**
 * @template TKey of array-key
 * @template T
 * @template-implements Collection<TKey,T>
 * @template-implements Selectable<TKey,T>
 */
class ArrayCollection implements Collection, Selectable
{
    /** @param array<TKey, T> $elements */
    public function __construct(private array $elements = [])
    {
    }

    /** @phpstan-return Collection<TKey, T>&Selectable<TKey,T> */
    public function matching(Criteria $criteria): Collection
    {
        return $this;
    }
}
