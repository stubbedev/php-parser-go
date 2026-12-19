<?php

namespace Nette\Forms;

class Container extends \Nette\ComponentModel\Container
{
    public function addText(string $name): Controls\TextInput
    {
        return new Controls\TextInput();
    }
}
