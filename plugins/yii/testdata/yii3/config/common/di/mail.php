<?php

declare(strict_types=1);

use App\Mail\MailerInterface;
use App\Mail\SmtpMailer;
use Yiisoft\Definitions\Reference;

/** @var array $params */

return [
    MailerInterface::class => [
        'class' => SmtpMailer::class,
        '__construct()' => [
            'host' => $params['mail']['host'],
        ],
    ],
    'mailer.smtp' => Reference::to(MailerInterface::class),
    'mailer.backup' => [
        'class' => SmtpMailer::class,
    ],
];
