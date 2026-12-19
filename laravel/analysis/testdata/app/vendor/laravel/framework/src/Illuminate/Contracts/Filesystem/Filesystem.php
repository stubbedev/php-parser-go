<?php
namespace Illuminate\Contracts\Filesystem;

interface Filesystem
{
    public function exists(string $path): bool;
}
