<?php

$params = require __DIR__ . '/params.php';
$db = require __DIR__ . '/db.php';

$config = [
    'id' => 'basic',
    'basePath' => dirname(__DIR__),
    'container' => [
        'definitions' => [
            'paymentGateway' => ['class' => \app\components\Payments::class],
        ],
        'singletons' => [
            \yii\mail\MailerInterface::class => [
                'class' => \app\components\Mailer::class,
            ],
        ],
    ],
    'components' => [
        'request' => [
            'cookieValidationKey' => YII_DEBUG ? 'debug' : 'secret',
        ],
        'user' => [
            'identityClass' => \app\models\User::class,
        ],
        'mailer' => \yii\mail\MailerInterface::class,
        'payments' => [
            'class' => 'app\components\Payments',
            'currency' => 'EUR',
        ],
        'db' => $db,
    ],
    'params' => $params,
];

if (YII_ENV_DEV) {
    $config['components']['profiler'] = [
        'class' => \app\components\Profiler::class,
    ];
}

return $config;
