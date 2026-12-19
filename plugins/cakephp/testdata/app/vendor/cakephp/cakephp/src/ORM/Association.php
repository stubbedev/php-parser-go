<?php
namespace Cake\ORM;

use Cake\ORM\Query\SelectQuery;

/**
 * @mixin \Cake\ORM\Table
 */
abstract class Association
{
    public function getName(): string
    {
        return '';
    }

    /**
     * @return \Cake\ORM\Table
     */
    public function getTarget(): Table
    {
        throw new \LogicException();
    }

    /**
     * @return \Cake\ORM\Query\SelectQuery<\Cake\Datasource\EntityInterface|array>
     */
    public function find(array|string|null $type = null, mixed ...$args): SelectQuery
    {
        throw new \LogicException();
    }

    public function __get(string $property): Association
    {
        throw new \LogicException();
    }

    public function __call(string $method, array $argument): mixed
    {
        return null;
    }
}
