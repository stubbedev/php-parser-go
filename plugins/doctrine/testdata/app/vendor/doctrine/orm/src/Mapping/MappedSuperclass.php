<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class MappedSuperclass
{
    public function __construct(mixed ...$options)
    {
    }
}
