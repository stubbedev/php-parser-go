<?php
namespace yii\db;

class ActiveQuery extends \yii\base\Component implements ActiveQueryInterface
{
    /**
     * @var string
     */
    public $modelClass;

    /**
     * @param string $modelClass
     * @param array $config
     */
    public function __construct($modelClass, $config = [])
    {
        $this->modelClass = $modelClass;
    }

    /**
     * @param string|array $condition
     * @return $this
     */
    public function where($condition)
    {
        return $this;
    }

    /**
     * @return $this
     */
    public function asArray($value = true)
    {
        return $this;
    }

    /**
     * @param Connection|null $db
     * @return array|ActiveRecord[]
     */
    public function all($db = null)
    {
        return [];
    }

    /**
     * @param Connection|null $db
     * @return ActiveRecord|array|null
     */
    public function one($db = null)
    {
        return null;
    }
}
