<?php

namespace Laminas\Mvc\Service;

class ServiceManagerConfig
{
    /** @var array<string, array<string, string>> */
    protected $config = [
        'aliases' => [
            'Config' => 'config',
            'application' => 'Application',
        ],
        'factories' => [
            'Application' => ApplicationFactory::class,
            'config' => ConfigFactory::class,
        ],
    ];
}
