<?php
namespace Doctrine\ODM\MongoDB\Mapping\Annotations;

use Attribute;

#[Attribute]
final class Field
{
    public function __construct(mixed ...$options)
    {
    }
}
