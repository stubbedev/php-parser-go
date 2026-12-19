<?php

namespace Laminas\View\Helper;

class EscapeHtml
{
    public function __invoke(string $value): string
    {
        return $value;
    }
}
