<?php

namespace App\Sales;

interface Messages
{
    /** @param string $message */
    public function addMessage($message);

    /** @return \string[] */
    public function getMessages();
}

final class Merger
{
    public function merge(Messages $from, Messages $to): void
    {
        foreach ($from->getMessages() as $message) {
            $to->addMessage($message);
        }
    }
}
