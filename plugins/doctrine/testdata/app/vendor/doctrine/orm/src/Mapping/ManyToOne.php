<?php
namespace Doctrine\ORM\Mapping;

use Attribute;

#[Attribute]
final class ManyToOne
{
    public function __construct(mixed ...$options)
    {
    }
}
