<?php
namespace Doctrine\ODM\MongoDB\Mapping\Annotations;

use Attribute;

#[Attribute]
final class Id
{
    public function __construct(mixed ...$options)
    {
    }
}
