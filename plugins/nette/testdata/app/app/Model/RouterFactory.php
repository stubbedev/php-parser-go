<?php

namespace App\Model;

final class RouterFactory
{
    public static function createRouter(): Router
    {
        return new Router();
    }
}
