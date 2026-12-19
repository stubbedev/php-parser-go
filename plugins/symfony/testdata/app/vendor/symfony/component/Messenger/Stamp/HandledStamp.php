<?php
namespace Symfony\Component\Messenger\Stamp;

final class HandledStamp implements StampInterface
{
    public function getResult(): mixed
    {
        return null;
    }
}
