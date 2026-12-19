<?php
namespace Symfony\Component\HttpFoundation;

class HeaderBag
{
    public function get(string $key, ?string $default = null): ?string
    {
        return $default;
    }
}
