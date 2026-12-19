<?php
namespace Illuminate\Support\Facades;

/**
 * @method static \Illuminate\Contracts\Filesystem\Filesystem disk(string|null $name = null)
 */
class Storage extends Facade
{
    protected static function getFacadeAccessor()
    {
        return 'filesystem';
    }
}
