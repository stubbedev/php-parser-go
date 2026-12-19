<?php
namespace App\Http;

use Illuminate\Support\Facades\Auth;
use Illuminate\Testing\TestResponse;

function macros(): void
{
    TestResponse::macro('assertTeapot', function (): TestResponse {
        $response = $this;
        return $this->assertBrewing();
    });
    Auth::macro('tidy', function (): void {
        $manager = $this;
    });
}
