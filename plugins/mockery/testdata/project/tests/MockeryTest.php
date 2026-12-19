<?php

namespace Tests;

use App\Account;
use App\Logger;
use App\Mailer;
use Mockery;
use Mockery\MockInterface;

final class MockeryTest
{
    public function testMocks(): void
    {
        $mailer = Mockery::mock(Mailer::class);
        $logger = Mockery::spy(Logger::class);
        $closed = (new Account('a@example.com'))->close($mailer, $logger);
        $expectation = $mailer->shouldReceive('send')->with('a@example.com', 'closed')->andReturn(true);
        $never = $mailer->shouldNotReceive('send', 'other');
        $named = Mockery::namedMock('FakeMailer', Mailer::class);
        $nameOnly = Mockery::namedMock(Mailer::class);
        $partial = Mockery::mock(Account::class . '[email]', ['b@example.com']);
        $email = $partial->email();
        $literal = Mockery::mock('App\Account[email]', ['b@example.com']);
        $literalEmail = $literal->email();
        $aliased = Mockery::mock('alias:' . Account::class);
        $overloaded = Mockery::mock('overload:App\Account');
        $several = Mockery::mock('App\Mailer, App\Logger');
        $sent = $several->send('a', 'b');
        $pair = Mockery::mock(Mailer::class, Logger::class);
        $withArgs = Mockery::mock(Account::class, ['c@example.com']);
        $missing = Mockery::mock('App\Missing');
        $bare = Mockery::mock();
        $made = Mockery::mock(Account::class)->makePartial();
        $ignoring = Mockery::spy(Logger::class)->shouldIgnoreMissing();
        $allows = $mailer->allows();
        $higher = $mailer->allows()->send('a', 'b');
        $expects = $mailer->expects()->send('a', 'b');
        $allowsNamed = $mailer->allows('send');
        $received = $logger->shouldHaveReceived('log');
    }

    public function testHelpers(): void
    {
        $mocked = mock(Mailer::class);
        $spied = spy(Logger::class);
        $helperNamed = namedMock('Named', Logger::class);
    }
}
