<?php
namespace Cake\ORM\Query;

use Cake\Database\Query\SelectQuery as DbSelectQuery;
use Cake\Datasource\ResultSetInterface;

/**
 * @template-covariant TSubject of \Cake\Datasource\EntityInterface|array
 * @extends \Cake\Database\Query\SelectQuery<TSubject>
 */
class SelectQuery extends DbSelectQuery
{
    /**
     * @return \Cake\Datasource\ResultSetInterface<array-key, TSubject>
     */
    public function all(): ResultSetInterface
    {
        throw new \LogicException();
    }

    /**
     * @return array<array-key, TSubject>
     */
    public function toArray(): array
    {
        return [];
    }

    /**
     * @return TSubject|null
     */
    public function first(): mixed
    {
        return null;
    }

    /**
     * @return TSubject
     */
    public function firstOrFail(): mixed
    {
        throw new \LogicException();
    }

    /**
     * @return static
     */
    public function contain(array|string $associations, \Closure|bool $override = false)
    {
        return $this;
    }

    public function count(): int
    {
        return 0;
    }
}
