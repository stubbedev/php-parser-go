<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class OneToOne
{
    public function __construct(mixed ...$options)
    {
    }
}
