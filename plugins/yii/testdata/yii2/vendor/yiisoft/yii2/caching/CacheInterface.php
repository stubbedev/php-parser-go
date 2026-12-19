<?php
namespace yii\caching;

interface CacheInterface
{
    /**
     * @param mixed $key
     * @return mixed
     */
    public function get($key);
}
