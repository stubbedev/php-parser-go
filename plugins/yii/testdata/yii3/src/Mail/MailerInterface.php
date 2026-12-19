<?php
namespace App\Mail;

interface MailerInterface
{
    public function send(string $to): bool;
}
