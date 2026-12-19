<?php

namespace Laminas\Form;

final class ConfigProvider
{
    /** @return array<string, mixed> */
    public function getDependencyConfig(): array
    {
        return [
            'aliases' => [
                FormElementManager::class => 'FormElementManager',
            ],
            'factories' => [
                'FormElementManager' => FormElementManagerFactory::class,
            ],
        ];
    }
}
