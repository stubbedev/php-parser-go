<?php
namespace yii\base;

class BaseObject
{
    /**
     * @return string
     */
    public static function className()
    {
        return get_called_class();
    }

    public function __get($name)
    {
        $getter = 'get' . $name;
        return $this->$getter();
    }

    public function __set($name, $value)
    {
        $setter = 'set' . $name;
        $this->$setter($value);
    }
}
