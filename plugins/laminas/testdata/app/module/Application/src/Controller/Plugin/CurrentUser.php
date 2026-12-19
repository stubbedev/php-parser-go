<?php

namespace Application\Controller\Plugin;

use Laminas\Mvc\Controller\Plugin\AbstractPlugin;

class CurrentUser extends AbstractPlugin
{
    public function __invoke(): ?string
    {
        return null;
    }
}
