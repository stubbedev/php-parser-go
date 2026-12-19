<?php
namespace yii\di;

use yii\base\Component;

class ServiceLocator extends Component
{
    /**
     * @param string $id
     * @param bool $throwException
     * @return object|null
     */
    public function get($id, $throwException = true)
    {
        return null;
    }

    /**
     * @param string $id
     * @return bool
     */
    public function has($id)
    {
        return false;
    }
}
