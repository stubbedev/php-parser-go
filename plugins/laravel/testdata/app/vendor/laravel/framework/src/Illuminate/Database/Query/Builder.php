<?php
namespace Illuminate\Database\Query;

class Builder
{
    /** @return $this */
    public function whereIn(string $column, array $values)
    {
        return $this;
    }

    /** @return $this */
    public function select($columns = ['*'])
    {
        $columns = func_get_args();
        return $this;
    }

    public function count(): int
    {
        return 0;
    }
}
