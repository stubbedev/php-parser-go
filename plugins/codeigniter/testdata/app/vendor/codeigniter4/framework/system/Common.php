<?php

use CodeIgniter\Cache\CacheInterface;
use CodeIgniter\Config\BaseConfig;
use CodeIgniter\HTTP\CLIRequest;
use CodeIgniter\HTTP\IncomingRequest;
use CodeIgniter\HTTP\ResponseInterface;
use CodeIgniter\Model;

if (! function_exists('config')) {
    /**
     * @template ConfigTemplate of BaseConfig
     *
     * @param class-string<ConfigTemplate>|string $name
     *
     * @return ($name is class-string<ConfigTemplate> ? ConfigTemplate : object|null)
     */
    function config(string $name, bool $getShared = true)
    {
        return null;
    }
}

if (! function_exists('model')) {
    /**
     * @template ModelTemplate of Model
     *
     * @param class-string<ModelTemplate>|string $name
     *
     * @return ($name is class-string<ModelTemplate> ? ModelTemplate : object|null)
     */
    function model(string $name, bool $getShared = true)
    {
        return null;
    }
}

if (! function_exists('service')) {
    /**
     * @param mixed ...$params
     */
    function service(string $name, ...$params): ?object
    {
        return null;
    }
}

if (! function_exists('single_service')) {
    /**
     * @param mixed ...$params
     */
    function single_service(string $name, ...$params): ?object
    {
        return null;
    }
}

if (! function_exists('request')) {
    /**
     * @return CLIRequest|IncomingRequest
     */
    function request()
    {
        return \Config\Services::request();
    }
}

if (! function_exists('response')) {
    function response(): ResponseInterface
    {
        return \Config\Services::response();
    }
}
