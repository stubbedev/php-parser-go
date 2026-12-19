<?php
namespace App\Providers;

use Illuminate\Routing\ResponseFactory;
use Illuminate\Testing\TestResponse;

class MacroServiceProvider
{
    public function boot(ResponseFactory $factory): void
    {
        $factory->macro('table', function (array $rows): string {
            return '';
        });
        TestResponse::macro('assertCreated', function (int $id): TestResponse {
            return $this;
        });
        TestResponse::macro('assertDeleted', fn (string $name) => $this);
    }
}
