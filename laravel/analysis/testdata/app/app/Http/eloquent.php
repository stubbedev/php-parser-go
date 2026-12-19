<?php
namespace App\Http;

use App\Models\Post;
use App\Models\User;

function models(User $user): void
{
    $where = User::where('email', 'x');
    $whereIn = User::whereIn('id', [1]);
    $count = User::count();
    $scope = User::active();
    $badScope = User::active('no');
    $dynamic = User::whereEmail('x');
    $first = User::where('email', 'x')->first();
    $posts = $user->posts;
    $profile = $user->profile;
    $author = (new Post())->author;
    $active = $user->active;
    $logins = $user->logins;
    $seen = $user->seen_at;
    $tags = $user->tags;
    $secret = $user->secret;
    $status = $user->status;
    $balance = $user->balance;
    $display = $user->display_name;
    $age = $user->age;
    $email = $user->email;
    $other = $user->unknown_column;
    $builder = Post::query();
    $published = Post::published();
    $instance = $user->where('email', 'x');
}

function builders(User $user): void
{
    $created = \App\Models\Comment::create([]);
    $selected = User::select('a', 'b');
    $relationFirst = $user->posts()->first();
    $relationCreate = $user->posts()->create([]);
}
