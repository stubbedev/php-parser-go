<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class Entity
{
    public function __construct(mixed ...$options)
    {
    }
}
