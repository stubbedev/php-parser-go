<?php

namespace App\Controllers;

use App\Models\NewsModel;
use CodeIgniter\Config\Factories;
use Config\Services;

class Home
{
    public function index(): void
    {
        $news = model('NewsModel');
        $byClass = model(NewsModel::class);
        $qualified = model('App\Models\UserModel');
        $unknownModel = model('Nope');
        $app = config('App');
        $pager = config('Pager');
        $unknownConfig = config('Nope');
        $request = service('request');
        $cache = single_service('cache');
        $greeter = service('greeter');
        $unknownService = service('nope');
        $static = Services::session();
        $staticOwn = Services::greeter();
        $factory = Factories::get('models', 'UserModel');
        $factoryConfig = Factories::get('config', 'App');
        $one = $news->find(1);
        $all = $news->findAll();
        $many = $news->find([1, 2]);
        $none = $news->find();
        $first = $news->where('id', 1)->first();
        $users = model('UserModel')->findAll();
        $user = model('UserModel')->find(1);
        $object = model('ObjectModel')->first();
        $plain = model('PlainModel')->first();
        $item = $news->find(1);
        if ($item === null) {
            return;
        }
        $id = $item->id;
        $title = $item->title;
        $headline = $item->headline;
        $body = $item->body;
        $views = $item->views;
        $score = $item->score;
        $published = $item->published;
        $tags = $item->tags;
        $meta = $item->meta;
        $link = $item->link;
        $created = $item->created_at;
        $slug = $item->slug;
        $other = $item->other;
        $item->missingMethod();
        $incoming = new \CodeIgniter\HTTP\IncomingRequest();
        $get = $incoming->getGet();
        $post = $incoming->getPost('name');
        $filteredPost = $incoming->getPost('name', FILTER_VALIDATE_INT);
        $server = $incoming->getServer();
        $time = $incoming->getServer('REQUEST_TIME');
        $host = $incoming->getServer('HTTP_HOST');
    }
}
