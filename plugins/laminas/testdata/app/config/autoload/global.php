<?php

use Application\Service\Mailer;
use Application\Service\MailerFactory;

return [
    'service_manager' => [
        'aliases' => [
            'mail' => 'mailer',
        ],
        'factories' => [
            'mailer' => MailerFactory::class,
            Mailer::class => MailerFactory::class,
        ],
    ],
];
