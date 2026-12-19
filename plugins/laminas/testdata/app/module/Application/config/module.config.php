<?php

namespace Application;

use Laminas\ServiceManager\Factory\InvokableFactory;

return [
    'controllers' => [
        'factories' => [
            Controller\IndexController::class => InvokableFactory::class,
        ],
        'aliases' => [
            'index' => Controller\IndexController::class,
        ],
    ],
    'controller_plugins' => [
        'invokables' => [
            'currentUser' => Controller\Plugin\CurrentUser::class,
        ],
    ],
    'view_helpers' => [
        'factories' => [
            'greeting' => View\GreetingFactory::class,
        ],
    ],
    'form_elements' => [
        'aliases' => [
            'email' => Form\EmailElement::class,
        ],
    ],
];
