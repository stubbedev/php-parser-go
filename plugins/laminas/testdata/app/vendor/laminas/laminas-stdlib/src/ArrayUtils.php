<?php

namespace Laminas\Stdlib;

abstract class ArrayUtils
{
    /**
     * @param array<mixed> $a
     * @param array<mixed> $b
     * @return array<mixed>
     */
    public static function merge(array $a, array $b): array
    {
        return $a + $b;
    }
}
