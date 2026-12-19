<?php
namespace Illuminate\Contracts\Auth;

interface Guard
{
    /** @return \Illuminate\Contracts\Auth\Authenticatable|null */
    public function user();
}
