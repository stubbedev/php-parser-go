<?php
namespace Cake\View;

class View
{
    public function initialize(): void
    {
    }

    /**
     * @return \Cake\View\Helper<\Cake\View\View>
     */
    public function loadHelper(string $name, array $config = []): Helper
    {
        throw new \LogicException();
    }

    /**
     * @return $this
     */
    public function addHelper(string $helper, array $options = [])
    {
        return $this;
    }

    /**
     * @return \Cake\View\Helper<\Cake\View\View>|null
     */
    public function __get(string $name): ?Helper
    {
        return null;
    }
}
