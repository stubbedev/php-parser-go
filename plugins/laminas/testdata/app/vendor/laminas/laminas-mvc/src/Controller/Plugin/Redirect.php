<?php

namespace Laminas\Mvc\Controller\Plugin;

class Redirect extends AbstractPlugin
{
    public function toRoute(string $route): string
    {
        return $route;
    }
}
