<?php
namespace Illuminate\Http;

class Request
{
    /** @return ($param is null ? \Illuminate\Routing\Route|null : object|string|null) */
    public function route($param = null, $default = null)
    {
    }

    /** @return mixed */
    public function user($guard = null)
    {
    }
}
