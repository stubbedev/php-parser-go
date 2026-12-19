<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class ManyToMany
{
    public function __construct(mixed ...$options)
    {
    }
}
