<?php
namespace App\Bus;

use App\Message\SendEmail;
use App\Message\UrgentEmail;
use App\Query\FindPost;
use Symfony\Component\Messenger\HandleTrait;

final class QueryBus
{
    use HandleTrait;

    public function run(): void
    {
        $post = $this->handle(new FindPost(1));
        $sent = $this->handle(new SendEmail('a@b.c'));
        $urgent = $this->handle(new UrgentEmail());
        $other = $this->handle(new \stdClass());
        echo $post->title;
    }
}
