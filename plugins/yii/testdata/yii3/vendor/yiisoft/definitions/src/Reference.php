<?php
namespace Yiisoft\Definitions;

final class Reference
{
    public static function to(mixed $id): self
    {
        return new self();
    }
}
