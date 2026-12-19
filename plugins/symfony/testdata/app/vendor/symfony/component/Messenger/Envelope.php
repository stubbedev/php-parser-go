<?php
namespace Symfony\Component\Messenger;

use Symfony\Component\Messenger\Stamp\StampInterface;

final class Envelope
{
    public function last(string $stampFqcn): ?StampInterface
    {
        return null;
    }

    public function all(?string $stampFqcn = null): array
    {
        return [];
    }
}
