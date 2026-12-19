<?php

namespace App;

class Account
{
    public function __construct(private string $email) {}

    public function email(): string
    {
        return $this->email;
    }

    public function close(Mailer $mailer, Logger $logger): bool
    {
        $logger->log($this->email);

        return $mailer->send($this->email, 'closed');
    }
}
