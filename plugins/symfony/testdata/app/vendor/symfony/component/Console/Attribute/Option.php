<?php
namespace Symfony\Component\Console\Attribute;

#[\Attribute(\Attribute::TARGET_PARAMETER | \Attribute::TARGET_PROPERTY)]
class Option
{
    public function __construct(string $description = '', public string $name = '', public array|string|null $shortcut = null)
    {
    }
}
