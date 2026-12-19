<?php

use App\Models\Admin;
use App\Models\User;

return [
    'defaults' => [
        'guard' => env('AUTH_GUARD', 'web'),
    ],
    'guards' => [
        'web' => ['driver' => 'session', 'provider' => 'users', 'remember' => env('REMEMBER', 60)],
        'admin' => ['driver' => 'session', 'provider' => 'admins'],
        'api' => ['driver' => 'token', 'provider' => 'users'],
    ],
    'providers' => [
        'users' => ['driver' => 'eloquent', 'model' => User::class],
        'admins' => ['driver' => 'eloquent', 'model' => Admin::class],
    ],
];
