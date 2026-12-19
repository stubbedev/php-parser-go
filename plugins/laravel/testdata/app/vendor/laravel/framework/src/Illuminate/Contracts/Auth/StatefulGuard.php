<?php
namespace Illuminate\Contracts\Auth;

interface StatefulGuard extends Guard
{
    public function login(Authenticatable $user, bool $remember = false): void;
}
