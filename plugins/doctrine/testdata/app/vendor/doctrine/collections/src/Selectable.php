<?php
namespace Doctrine\Common\Collections;

/**
 * @template TKey as array-key
 * @template-covariant T
 */
interface Selectable
{
    /** @return ReadableCollection<TKey,T> */
    public function matching(Criteria $criteria): ReadableCollection;
}
