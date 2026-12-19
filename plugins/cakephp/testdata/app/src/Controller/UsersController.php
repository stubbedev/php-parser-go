<?php
declare(strict_types=1);

namespace App\Controller;

class UsersController extends AppController
{
    protected ?string $defaultTable = 'Blog.Posts';

    public function index(): void
    {
        $posts = $this->Posts;
        $fetched = $this->fetchTable();
        $users = $this->Users;
    }
}
