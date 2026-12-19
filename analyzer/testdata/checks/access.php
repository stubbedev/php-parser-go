<?php

namespace Checks\Access;

class Vault
{
    public const OPEN = 1;
    protected const SEALED = 2;
    private const SECRET = 3;

    public private(set) int $count = 0;
    protected string $label = '';
    private string $code = '';

    public function __construct(public readonly string $owner)
    {
        $this->count = 1;
    }

    public function open(): int
    {
        return self::SECRET + $this->hidden();
    }

    protected function guarded(): int
    {
        return self::SEALED;
    }

    private function hidden(): int
    {
        return strlen($this->code);
    }

    public static function make(): static
    {
        return new static('make');
    }

    public function rename(string $owner): void
    {
        $this->owner = $owner;
    }
}

class Safe extends Vault
{
    public function peek(): int
    {
        $this->label = 'peek';
        return $this->guarded() + self::SEALED;
    }

    public function steal(): int
    {
        return $this->hidden();
    }

    public function reset(): void
    {
        $this->count = 0;
    }
}

class Magic
{
    private function secret(): int
    {
        return 1;
    }

    public function __call(string $name, array $args): mixed
    {
        return null;
    }
}

function outside(Vault $vault, Magic $magic): void
{
    $vault->guarded();
    $vault->hidden();
    echo $vault->code;
    echo Vault::SEALED;
    echo Vault::OPEN;
    $vault->count = 2;
    $vault->owner = 'thief';
    Vault::open();
    Vault::make();
    $magic->secret();
    $vault->open(...);
    strlen(string: 'named');
    strlen(text: 'named');
    sprintf(format: '%s', values: 'variadic');
}

$bound = function (Vault $vault): int {
    return $vault->hidden();
};
