<?php
namespace yii\di;

use yii\base\Component;

class Container extends Component
{
    /**
     * @param string $class
     * @param array $params
     * @param array $config
     * @return object
     */
    public function get($class, $params = [], $config = [])
    {
        return new \stdClass();
    }
}
