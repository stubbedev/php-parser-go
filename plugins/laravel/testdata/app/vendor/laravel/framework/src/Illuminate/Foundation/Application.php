<?php
namespace Illuminate\Foundation;

class Application
{
    public function registerCoreContainerAliases()
    {
        foreach ([
            'auth' => [\Illuminate\Auth\AuthManager::class, \Illuminate\Contracts\Auth\Factory::class],
            'auth.driver' => [\Illuminate\Contracts\Auth\Guard::class],
            'filesystem.disk' => [\Illuminate\Contracts\Filesystem\Filesystem::class],
        ] as $key => $aliases) {
            foreach ($aliases as $alias) {
                $this->alias($key, $alias);
            }
        }
    }
}
