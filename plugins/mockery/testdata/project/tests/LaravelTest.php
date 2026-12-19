<?php

namespace Tests;

use App\Logger;
use App\Mailer;
use Illuminate\Foundation\Testing\Concerns\InteractsWithContainer;

final class LaravelTest
{
    use InteractsWithContainer;

    public function testContainerMocks(): void
    {
        $mailer = $this->mock(Mailer::class);
        $logger = $this->spy(Logger::class);
        $partial = $this->partialMock(Mailer::class, function ($mock) {
            $mock->shouldReceive('send')->andReturn(true);
        });
    }
}
