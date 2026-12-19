<?php
namespace Doctrine\ODM\MongoDB\Mapping\Annotations;

use Attribute;

#[Attribute]
final class ReferenceMany
{
    public function __construct(mixed ...$options)
    {
    }
}
