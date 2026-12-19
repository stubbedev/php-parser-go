<?php

namespace App\Presentation\Home;

use Nette\Application\UI\Control;
use Nette\Forms\Form;

class PollControl extends Control
{
    protected function createComponentVote(): Form
    {
        return new Form();
    }
}
