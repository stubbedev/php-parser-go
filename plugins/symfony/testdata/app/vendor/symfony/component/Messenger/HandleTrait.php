<?php
namespace Symfony\Component\Messenger;

trait HandleTrait
{
    private MessageBusInterface $messageBus;

    private function handle(object $message, array $stamps = []): mixed
    {
        return null;
    }
}
