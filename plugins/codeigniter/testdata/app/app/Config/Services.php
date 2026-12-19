<?php

namespace Config;

use App\Libraries\Greeter;
use CodeIgniter\Config\BaseService;

class Services extends BaseService
{
    public static function greeter(bool $getShared = true): Greeter
    {
        return new Greeter();
    }
}
