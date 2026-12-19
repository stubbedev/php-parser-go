<?php
namespace Doctrine\ODM\MongoDB\Mapping\Annotations;

use Attribute;

#[Attribute]
final class Document
{
    public function __construct(mixed ...$options)
    {
    }
}
