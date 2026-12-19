<?php

namespace App;

class Account
{
    public int $balance = 0;

    public function deposit(int $amount): void
    {
        $this->balance += $amount;
    }

    public function owner(): ?Owner
    {
        return null;
    }
}

class Owner
{
    public function name(): string
    {
        return 'owner';
    }
}

function undefined(): int
{
    return $missing;
}

function possibly(bool $flag): int
{
    if ($flag) {
        $value = 1;
    }
    return $value;
}

function unknownClass(): void
{
    new Missing();
}

function unknownFunction(): void
{
    does_not_exist();
}

function unknownMethod(Account $account): void
{
    $account->withdraw(1);
}

function unknownProperty(Account $account): int
{
    return $account->total;
}

function unknownConstant(): int
{
    return Account::LIMIT + NOT_DEFINED;
}

function arguments(Account $account): void
{
    $account->deposit();
    $account->deposit(1, 2);
    $account->deposit('ten');
}

function possiblyInvalid(Account $account, int|string $amount): void
{
    $account->deposit($amount);
}

function wrongReturn(): string
{
    return 42;
}

function possiblyWrongReturn(bool $flag): string
{
    return $flag ? 'yes' : null;
}

function nullCalls(Account $account): string
{
    $owner = $account->owner();
    return $owner->name();
}

function nullAlways(): void
{
    $nothing = null;
    $nothing->name();
}

function onScalar(int $n): void
{
    $n->name();
}

function coalesced(array $values): mixed
{
    return $undefinedButIsset ?? $values['key'] ?? unknownThing() ?? null;
}
