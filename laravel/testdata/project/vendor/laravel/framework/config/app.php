<?php
use Illuminate\Support\Facades\Facade;
return [
    'name' => env('APP_NAME', 'Laravel'),
    'aliases' => Facade::defaultAliases()->merge([
        'Example' => App\Facades\Example::class,
    ])->toArray(),
];