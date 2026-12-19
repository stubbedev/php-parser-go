<?php

namespace Laminas\Form;

use Psr\Container\ContainerInterface;

final class FormElementManagerFactory
{
    public function __invoke(ContainerInterface $container, string $name, ?array $options = null): FormElementManager
    {
        return new FormElementManager();
    }
}
