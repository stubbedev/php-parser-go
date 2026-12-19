<?php

namespace Laminas\Mvc\Controller;

use Laminas\Mvc\Controller\Plugin\Params;
use Laminas\Mvc\Controller\Plugin\Redirect;
use Laminas\ServiceManager\AbstractPluginManager;
use Laminas\ServiceManager\Factory\InvokableFactory;

/**
 * @extends AbstractPluginManager<Plugin\AbstractPlugin>
 */
class PluginManager extends AbstractPluginManager
{
    /** @var array<string, string> */
    protected $aliases = [
        'params' => Params::class,
        'Params' => Params::class,
        'redirect' => Redirect::class,
    ];

    /** @var array<string, string> */
    protected $factories = [
        Params::class => InvokableFactory::class,
        Redirect::class => InvokableFactory::class,
    ];
}
