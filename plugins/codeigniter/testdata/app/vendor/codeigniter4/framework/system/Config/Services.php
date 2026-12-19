<?php

namespace CodeIgniter\Config;

use CodeIgniter\Cache\CacheInterface;
use CodeIgniter\HTTP\CLIRequest;
use CodeIgniter\HTTP\IncomingRequest;
use CodeIgniter\HTTP\ResponseInterface;
use CodeIgniter\Session\Session;

class Services extends BaseService
{
    /**
     * @return CacheInterface
     */
    public static function cache(?\Config\Cache $config = null, bool $getShared = true)
    {
        throw new \LogicException();
    }

    /**
     * @return CLIRequest|IncomingRequest
     */
    public static function request(?\Config\App $config = null, bool $getShared = true)
    {
        throw new \LogicException();
    }

    /**
     * @return ResponseInterface
     */
    public static function response(?\Config\App $config = null, bool $getShared = true)
    {
        throw new \LogicException();
    }

    /**
     * @return Session
     */
    public static function session(?\Config\Session $config = null, bool $getShared = true)
    {
        throw new \LogicException();
    }

    public static function reset(bool $initAutoloader = true)
    {
    }
}
