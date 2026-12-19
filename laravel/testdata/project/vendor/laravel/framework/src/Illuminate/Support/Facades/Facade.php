<?php
namespace Illuminate\Support\Facades;

use Illuminate\Support\Collection;

abstract class Facade
{
    public static function defaultAliases()
    {
        return new Collection([
            'App' => App::class,
            'Redis' => Redis::class,
        ]);
    }
}