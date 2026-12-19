<?php
namespace Cake\View;

/**
 * @template TView of \Cake\View\View
 */
class Helper
{
    public function __get(string $name): ?Helper
    {
        return null;
    }
}
