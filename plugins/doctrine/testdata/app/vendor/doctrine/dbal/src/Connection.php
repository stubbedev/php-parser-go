<?php
namespace Doctrine\DBAL;

class Connection
{
    /** @return array<string, mixed>|false */
    public function fetchAssociative(string $query, array $params = [], array $types = []): array|false
    {
        return false;
    }

    /** @return mixed|false */
    public function fetchOne(string $query, array $params = [], array $types = []): mixed
    {
        return false;
    }

    /** @return list<array<string,mixed>> */
    public function fetchAllAssociative(string $query, array $params = [], array $types = []): array
    {
        return [];
    }

    /** @return list<mixed> */
    public function fetchFirstColumn(string $query, array $params = [], array $types = []): array
    {
        return [];
    }
}
