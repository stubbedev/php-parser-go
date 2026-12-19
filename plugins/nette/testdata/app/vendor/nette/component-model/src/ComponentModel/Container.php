<?php

namespace Nette\ComponentModel;

class Container extends Component
{
    /**
     * @return ($throw is true ? IComponent : ?IComponent)
     */
    final public function getComponent(string $name, bool $throw = true): ?IComponent
    {
        return null;
    }
}
