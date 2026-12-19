<?php

namespace Tests;

use App\Clock;
use App\Scheduler;
use App\Timer;
use Prophecy\Argument;
use Prophecy\PhpUnit\ProphecyTrait;
use Prophecy\Prophet;

final class ProphecyTest
{
    use ProphecyTrait;

    public function testProphecies(): void
    {
        $clock = $this->prophesize(Clock::class);
        $method = $clock->now();
        $stubbed = $clock->now()->willReturn(5)->shouldBeCalled();
        $revealed = $clock->reveal();
        $due = (new Scheduler($clock->reveal()))->due(3);
        $time = $revealed->now();
        $both = $clock->willImplement(Timer::class);
        $elapsed = $both->reveal()->elapsed();
        $extended = $this->prophesize(Clock::class)->willExtend(Scheduler::class)->reveal();
        $anything = $this->prophesize();
        $prophet = (new Prophet())->prophesize(Timer::class);
        $timer = $prophet->reveal();
        $argument = $prophet->elapsed(Argument::any())->shouldHaveBeenCalled();
    }
}
