<?php
declare(strict_types=1);

namespace App\View;

use Cake\View\View;

class AppView extends View
{
    public function initialize(): void
    {
        $html = $this->Html;
        $link = $this->Html->link('a', '/');
        $loaded = $this->loadHelper('Html');
        $missing = $this->Nope;
    }
}
