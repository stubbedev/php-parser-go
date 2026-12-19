<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class Column
{
    public function __construct(mixed ...$options)
    {
    }
}
