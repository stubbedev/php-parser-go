<?php
namespace Illuminate\Filesystem;

use Illuminate\Contracts\Filesystem\Filesystem;

class FilesystemAdapter implements Filesystem
{
    public function exists(string $path): bool
    {
        return true;
    }

    /** @return $this */
    public function assertExists(string $path)
    {
        return $this;
    }
}
