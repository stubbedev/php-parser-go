<?php
namespace app\components;

use yii\base\Component;

class Payments extends Component
{
    /**
     * @var string
     */
    public $currency = 'USD';

    public function charge(int $cents): bool
    {
        return $cents > 0;
    }

    public function getBalance(): int
    {
        return 0;
    }

    public function setLimit(int $limit): void
    {
    }
}
