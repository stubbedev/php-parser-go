<?php
namespace yii\web;

/**
 * @property-read string|int|null $id
 */
class User extends \yii\base\Component
{
    /**
     * @var string
     */
    public $identityClass;

    /**
     * @param bool $autoRenew
     * @return IdentityInterface|null
     */
    public function getIdentity($autoRenew = true)
    {
        return null;
    }
}
