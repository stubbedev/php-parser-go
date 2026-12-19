<?php
namespace App\QueryHandler;

use App\Entity\Post;
use App\Query\FindPost;

final class FindPostHandler
{
    public function __invoke(FindPost $query): Post
    {
        return new Post();
    }
}
