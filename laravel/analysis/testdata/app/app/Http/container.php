<?php
namespace App\Http;

use Illuminate\Contracts\Filesystem\Filesystem;
use Illuminate\Support\Facades\Storage;
use Illuminate\Testing\TestResponse;

function services(Filesystem $disk, TestResponse $response): void
{
    $asserted = $disk->assertExists('a');
    $missing = $disk->assertGone('a');
    $created = $response->assertCreated(1);
    $wrong = $response->assertCreated('one');
    $deleted = $response->assertDeleted('x');
    $stored = Storage::disk('local')->assertExists('a');
}
