<?php

namespace Nette\ComponentModel;

trait ArrayAccess
{
    /** @param string $name */
    public function offsetGet($name): IComponent
    {
        return $this->getComponent($name);
    }
}
