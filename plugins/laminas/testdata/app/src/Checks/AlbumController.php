<?php

namespace Checks;

use Laminas\Mvc\Controller\AbstractActionController;

class AlbumController extends AbstractActionController
{
    public function indexAction(): void
    {
        $params = $this->params();
        $id = $this->params('id');
        $route = $this->params()->fromRoute('id');
        $redirect = $this->redirect();
        $target = $this->redirect()->toRoute('home');
        $user = $this->currentUser();
        $plugin = $this->plugin('redirect');
        $missing = $this->nothing();
    }
}
