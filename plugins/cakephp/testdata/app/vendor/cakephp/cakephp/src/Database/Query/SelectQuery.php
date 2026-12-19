<?php
namespace Cake\Database\Query;

/**
 * @template-covariant T of mixed
 */
class SelectQuery
{
    /**
     * @return $this
     */
    public function where(array|string|null $conditions = null, array $types = [], bool $overwrite = false)
    {
        return $this;
    }

    /**
     * @return $this
     */
    public function orderBy(array|string $fields, bool $overwrite = false)
    {
        return $this;
    }

    /**
     * @return $this
     */
    public function limit(?int $limit)
    {
        return $this;
    }
}
