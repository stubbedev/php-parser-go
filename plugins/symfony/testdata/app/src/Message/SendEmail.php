<?php
namespace App\Message;

final class SendEmail
{
    public function __construct(public string $to)
    {
    }
}
