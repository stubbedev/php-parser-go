<?php
namespace App\MessageHandler;

use App\Message\Ping;
use Symfony\Component\Messenger\Attribute\AsMessageHandler;

final class PingHandler
{
    #[AsMessageHandler]
    public function onPing(Ping $ping): void
    {
    }
}
