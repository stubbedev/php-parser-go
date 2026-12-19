<?php

namespace Application\Service;

class SettingsFactory
{
    /** @return Settings */
    public function __invoke()
    {
        return new Settings();
    }
}
