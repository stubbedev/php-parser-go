<?php
namespace Illuminate\Contracts\Auth;

interface Factory
{
    /** @return \Illuminate\Contracts\Auth\Guard|\Illuminate\Contracts\Auth\StatefulGuard */
    public function guard(string|null $name = null);
}
