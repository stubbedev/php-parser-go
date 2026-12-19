<?php

namespace App\Presentation\Home;

use Nette\Application\UI\Presenter;
use Nette\Forms\Form;

class HomePresenter extends Presenter
{
    protected function createComponentPoll(): PollControl
    {
        return new PollControl();
    }

    protected function createComponentSignInForm(): Form
    {
        return new Form();
    }

    public function actionDefault(): void
    {
        $poll = $this->getComponent('poll');
        $maybe = $this->getComponent('poll', false);
        $form = $this['signInForm'];
        $byOffset = $this->offsetGet('signInForm');
        $vote = $this->getComponent('poll-vote');
        $field = $this->getComponent('signInForm-email');
        $unknown = $this->getComponent('nothing');
        $started = $this->onStartup($this);
    }
}
