<?php

namespace Magento\Framework\Component;

class ComponentRegistrar
{
    public const MODULE = 'module';
    public const LIBRARY = 'library';
    public const THEME = 'theme';

    public static function register($type, $componentName, $path)
    {
    }
}
