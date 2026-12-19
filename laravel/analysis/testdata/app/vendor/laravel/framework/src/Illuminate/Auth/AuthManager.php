<?php
namespace Illuminate\Auth;

use Illuminate\Contracts\Auth\Factory;

/**
 * @mixin \Illuminate\Contracts\Auth\Guard
 * @mixin \Illuminate\Contracts\Auth\StatefulGuard
 */
class AuthManager implements Factory
{
    public function guard(string|null $name = null)
    {
    }

    public function __call($method, $parameters)
    {
    }
}
