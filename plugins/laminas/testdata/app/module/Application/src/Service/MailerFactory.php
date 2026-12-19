<?php

namespace Application\Service;

use Psr\Container\ContainerInterface;

class MailerFactory
{
    public function __invoke(ContainerInterface $container): Mailer
    {
        return new Mailer();
    }
}
