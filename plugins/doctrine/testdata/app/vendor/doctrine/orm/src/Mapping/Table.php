<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class Table
{
    public function __construct(mixed ...$options)
    {
    }
}
