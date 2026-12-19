<?php
namespace App\Http;

use App\Models\Profile;
use App\Models\User;
use Illuminate\Contracts\Routing\ResponseFactory;
use Illuminate\Http\Request;

function factories(Request $request, ResponseFactory $responses): void
{
    $one = User::factory()->create();
    $admin = User::factory()->admin()->create();
    $many = User::factory()->count(3)->create();
    $counted = User::factory(2)->create();
    $route = $request->route('user')->id;
    $current = $request->route();
    $table = $responses->table([]);
    $profile = Profile::factory()->create();
    $profiles = Profile::factory(2)->create();
}
