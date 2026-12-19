<?php
namespace Doctrine\ORM;

use Doctrine\ORM\Query\Expr;

class QueryBuilder
{
    public function expr(): Expr
    {
        return new Expr();
    }

    public function getQuery(): Query
    {
        return new Query();
    }

    /** @return $this */
    public function setParameter(string|int $key, mixed $value, mixed $type = null): static
    {
        return $this;
    }

    /** @return $this */
    public function setMaxResults(int|null $maxResults): static
    {
        return $this;
    }

    /** @return $this */
    public function select(mixed ...$select): static
    {
        return $this;
    }

    /** @return $this */
    public function addSelect(mixed ...$select): static
    {
        return $this;
    }

    /** @return $this */
    public function from(string $from, string $alias, string|null $indexBy = null): static
    {
        return $this;
    }

    /** @return $this */
    public function indexBy(string $alias, string $indexBy): static
    {
        return $this;
    }

    /** @return $this */
    public function join(string $join, string $alias, string|null $conditionType = null, mixed $condition = null, string|null $indexBy = null): static
    {
        return $this;
    }

    /** @return $this */
    public function leftJoin(string $join, string $alias, string|null $conditionType = null, mixed $condition = null, string|null $indexBy = null): static
    {
        return $this;
    }

    /** @return $this */
    public function where(mixed ...$predicates): static
    {
        return $this;
    }

    /** @return $this */
    public function andWhere(mixed ...$where): static
    {
        return $this;
    }

    /** @return $this */
    public function orderBy(string $sort, string|null $order = null): static
    {
        return $this;
    }
}
