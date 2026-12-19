<?php
namespace Doctrine\Common\Collections;

final class Criteria
{
    public static function create(): static
    {
        return new static();
    }

    /** @return $this */
    public function where(mixed $expression): static
    {
        return $this;
    }

    /** @param array<string, string> $orderings */
    public function orderBy(array $orderings): static
    {
        return $this;
    }
}
