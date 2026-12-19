<?php
namespace Yiisoft\Cache;

final class Cache implements CacheInterface
{
    public function getOrSet(string $key, callable $callable): mixed
    {
        return $callable();
    }
}
