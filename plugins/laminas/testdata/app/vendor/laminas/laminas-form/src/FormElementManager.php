<?php

namespace Laminas\Form;

use Laminas\ServiceManager\AbstractPluginManager;
use Laminas\ServiceManager\Factory\InvokableFactory;

/**
 * @extends AbstractPluginManager<ElementInterface>
 */
class FormElementManager extends AbstractPluginManager
{
    /** @var array<string, string> */
    protected $aliases = [
        'text' => Element\Text::class,
    ];

    /** @var array<string, string> */
    protected $factories = [
        Element\Text::class => InvokableFactory::class,
    ];
}
