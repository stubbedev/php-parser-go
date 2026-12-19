<?php
namespace Cake\Controller\Component;

use Cake\Controller\Component;

/**
 * @method void success(string $message, array $options = [])
 * @method void error(string $message, array $options = [])
 */
class FlashComponent extends Component
{
    public function set(\Throwable|string $message, array $options = []): void
    {
    }
}
