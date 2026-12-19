<?php
namespace Doctrine\ORM;

final class Query extends AbstractQuery
{
    public function getDQL(): string|null
    {
        return null;
    }
}
