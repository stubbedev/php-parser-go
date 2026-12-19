<?php

declare(strict_types=1);

// Do not edit. Content will be replaced.
return [
    '/' => [
        'di' => [
            'yiisoft/cache' => [
                'config/di.php',
            ],
            '/' => [
                'common/di/*.php',
            ],
        ],
        'di-web' => [
            '/' => [
                '$di',
                'web/di/*.php',
            ],
        ],
        'di-providers' => [
            '/' => [
                'common/providers.php',
            ],
        ],
        'params' => [
            '/' => [
                'common/params.php',
            ],
        ],
    ],
    'dev' => [
        'di' => [
            '/' => [
                'dev/di.php',
            ],
        ],
    ],
];
