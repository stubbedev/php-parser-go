<?php

namespace App\Model;

class Account
{
    use \Nette\SmartObject;

    /** @var array<callable(self): void> */
    public array $onLogin = [];

    public function getName(): string
    {
        return 'name';
    }

    public function isActive(): bool
    {
        return true;
    }
}
