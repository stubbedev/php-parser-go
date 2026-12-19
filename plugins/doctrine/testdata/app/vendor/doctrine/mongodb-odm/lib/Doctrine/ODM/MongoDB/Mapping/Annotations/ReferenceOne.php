<?php
namespace Doctrine\ODM\MongoDB\Mapping\Annotations;

use Attribute;

#[Attribute]
final class ReferenceOne
{
    public function __construct(mixed ...$options)
    {
    }
}
