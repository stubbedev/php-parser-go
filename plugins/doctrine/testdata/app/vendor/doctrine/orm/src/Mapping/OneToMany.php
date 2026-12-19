<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class OneToMany
{
    public function __construct(mixed ...$options)
    {
    }
}
