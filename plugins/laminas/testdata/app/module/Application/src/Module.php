<?php

namespace Application;

use Laminas\Stdlib\ArrayUtils;

class Module
{
    /** @return array<string, mixed> */
    public function getConfig(): array
    {
        /** @var array<string, mixed> $config */
        $config = include __DIR__ . '/../config/module.config.php';
        return $config;
    }

    /** @return array<string, mixed> */
    public function getServiceConfig(): array
    {
        return ArrayUtils::merge(
            ['invokables' => ['clock' => Service\Clock::class]],
            ['factories' => ['settings' => Service\SettingsFactory::class]],
        );
    }
}
