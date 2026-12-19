<?php
namespace Symfony\Component\Serializer;

interface SerializerInterface
{
    public function deserialize(mixed $data, string $type, string $format, array $context = []): mixed;
}
