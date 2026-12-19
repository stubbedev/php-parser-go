<?php
namespace Symfony\Component\Console\Input;

class InputArgument
{
    public const REQUIRED = 1;
    public const OPTIONAL = 2;
    public const IS_ARRAY = 4;

    public function __construct(string $name, ?int $mode = null, string $description = '', mixed $default = null)
    {
    }
}
