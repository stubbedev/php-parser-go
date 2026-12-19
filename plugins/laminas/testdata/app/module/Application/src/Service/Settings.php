<?php

namespace Application\Service;

use Laminas\Stdlib\AbstractOptions;

class Settings extends AbstractOptions
{
    public function getSiteName(): string
    {
        return 'site';
    }

    public function isDebug(): bool
    {
        return false;
    }
}
