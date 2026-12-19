<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class GeneratedValue
{
    public function __construct(mixed ...$options)
    {
    }
}
