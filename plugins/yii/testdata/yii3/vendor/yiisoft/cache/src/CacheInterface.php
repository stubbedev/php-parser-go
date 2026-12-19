<?php
namespace Yiisoft\Cache;

interface CacheInterface
{
    public function getOrSet(string $key, callable $callable): mixed;
}
