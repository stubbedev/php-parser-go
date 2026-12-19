<?php

namespace Laminas\View;

use Laminas\ServiceManager\AbstractPluginManager;
use Laminas\ServiceManager\Factory\InvokableFactory;

/**
 * @extends AbstractPluginManager<callable>
 */
class HelperPluginManager extends AbstractPluginManager
{
    /** @var array<string, string> */
    protected $aliases = [
        'escapeHtml' => Helper\EscapeHtml::class,
    ];

    /** @var array<string, string> */
    protected $factories = [
        Helper\EscapeHtml::class => InvokableFactory::class,
    ];
}
