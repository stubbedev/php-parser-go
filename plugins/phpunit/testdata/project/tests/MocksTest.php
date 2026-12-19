<?php

namespace Tests;

use App\Billing;
use App\Clock;
use App\Gateway;
use App\Invoice;
use App\Invoices;
use PHPUnit\Framework\TestCase;

final class MocksTest extends TestCase
{
    public function testMocks(): void
    {
        $invoices = $this->createMock(Invoices::class);
        $clock = $this->createStub(Clock::class);
        $configured = $this->createConfiguredMock(Clock::class, ['now' => 1]);
        $partial = $this->createPartialMock(Invoice::class, ['total']);
        $both = $this->createMockForIntersectionOfInterfaces([Invoices::class, Clock::class]);
        $abstract = $this->getMockForAbstractClass(Gateway::class);
        $built = $this->getMockBuilder(Invoices::class)->disableOriginalConstructor()->onlyMethods(['find'])->setConstructorArgs([])->getMock();
        $builder = $this->getMockBuilder(Gateway::class);
        $chained = $builder->disableOriginalConstructor();
        $gateway = $chained->getMockForAbstractClass();
        $stubbed = $invoices->method('find')->with(1)->willReturn(new Invoice(5));
        $expected = $invoices->expects($this->once());
        $billing = new Billing($invoices, $clock);
        $total = $partial->total();
        $now = $configured->now();
        $charged = $abstract->charge(new Invoice(1)) && $gateway->charge(new Invoice(2));
        $found = $built->find(1);
        $either = $both->now();
        $static = self::createStub(Invoices::class);
        $unknown = $this->createMock($this->name());
    }

    private function name(): string
    {
        return Clock::class;
    }
}
