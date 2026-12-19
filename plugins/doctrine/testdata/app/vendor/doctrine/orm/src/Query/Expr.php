<?php
namespace Doctrine\ORM\Query;

class Expr
{
    public function andX(Expr\Comparison|Expr\Andx|string ...$x): Expr\Andx
    {
        return new Expr\Andx();
    }

    public function eq(mixed $x, mixed $y): Expr\Comparison
    {
        return new Expr\Comparison();
    }

    public function like(string $x, mixed $y): Expr\Comparison
    {
        return new Expr\Comparison();
    }

    public function isNull(string $x): string
    {
        return $x;
    }
}
