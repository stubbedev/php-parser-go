<?php
namespace yii\di;

class Instance
{
    /**
     * @param string $reference
     * @return static
     */
    public static function of($reference)
    {
        return new static();
    }
}
