<?php
namespace App\Mail;

final class SmtpMailer implements MailerInterface
{
    public function __construct(private string $host = 'localhost')
    {
    }

    public function send(string $to): bool
    {
        return $to !== $this->host;
    }
}
