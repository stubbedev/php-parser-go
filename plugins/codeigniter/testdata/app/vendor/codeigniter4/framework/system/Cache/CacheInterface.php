<?php

namespace CodeIgniter\Cache;

interface CacheInterface
{
    public function get(string $key): mixed;
}
